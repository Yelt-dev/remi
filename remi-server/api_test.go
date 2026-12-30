package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	store := newStore(t)
	auth, err := NewAuth(store, os.Getenv("REMI_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, auth: auth}
	srv := httptest.NewServer(securityHeaders(app.routes()))
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url, body string) (*http.Response, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

const pill = `{"kind":"medicamento","subject":"Ibuprofeno","date":"2027-01-01","end_date":"2027-01-21",
	"times":["08:00"],"repeat":"daily","active":true}`

func TestReminderLifecycle(t *testing.T) {
	srv := newServer(t)

	resp, created := do(t, "POST", srv.URL+"/api/reminders", pill)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %v", resp.StatusCode, created)
	}
	id := int(created["id"].(float64))
	path := srv.URL + "/api/reminders/" + strconv.Itoa(id)

	if resp, _ := do(t, "PUT", path, strings.Replace(pill, "08:00", "09:00", 1)); resp.StatusCode != http.StatusOK {
		t.Fatalf("update: %d", resp.StatusCode)
	}
	if resp, _ := do(t, "PUT", srv.URL+"/api/reminders/9999", pill); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("update missing: %d, want 404", resp.StatusCode)
	}
	if resp, _ := do(t, "DELETE", path, ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d", resp.StatusCode)
	}
}

func TestValidationErrorsAreUserFacing(t *testing.T) {
	srv := newServer(t)
	resp, body := do(t, "POST", srv.URL+"/api/reminders", strings.Replace(pill, `"Ibuprofeno"`, `""`, 1))
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body["error"].(string), "medicamento") {
		t.Fatalf("got %d %v", resp.StatusCode, body)
	}
	if resp, _ := do(t, "POST", srv.URL+"/api/reminders", "{nope"); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed JSON: %d", resp.StatusCode)
	}
}

func TestPreviewUsesName(t *testing.T) {
	srv := newServer(t)
	do(t, "PUT", srv.URL+"/api/settings", `{"name":"Alex"}`)
	req, _ := http.NewRequest("POST", srv.URL+"/api/preview", strings.NewReader(`{"kind":"llamada","subject":"mamá","repeat":"daily","times":["18:00"]}`))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var msgs []string
	json.NewDecoder(resp.Body).Decode(&msgs)
	if len(msgs) != 1 || msgs[0] != "📞 Alex, ¿ya llamaste a mamá hoy?" {
		t.Fatalf("preview = %v", msgs)
	}
}

func TestLogin(t *testing.T) {
	t.Setenv("REMI_PASSWORD", "secreto")
	srv := newServer(t)
	login := func(pass string) *http.Response {
		resp, _ := do(t, "POST", srv.URL+"/api/login", `{"password":"`+pass+`"}`)
		return resp
	}
	withCookie := func(c *http.Cookie) int {
		req, _ := http.NewRequest("GET", srv.URL+"/api/reminders", nil)
		if c != nil {
			req.AddCookie(c)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	if got := withCookie(nil); got != http.StatusUnauthorized {
		t.Fatalf("no session: %d, want 401", got)
	}
	if resp, _ := do(t, "GET", srv.URL+"/healthz", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz must stay public: %d", resp.StatusCode)
	}
	if resp, _ := do(t, "GET", srv.URL+"/", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("the web must load to show the login: %d", resp.StatusCode)
	}
	if resp := login("nope"); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", resp.StatusCode)
	}

	resp := login("secreto")
	if resp.StatusCode != http.StatusNoContent || len(resp.Cookies()) != 1 {
		t.Fatalf("login: %d, cookies %v", resp.StatusCode, resp.Cookies())
	}
	c := resp.Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie flags: %+v", c)
	}
	if got := withCookie(c); got != http.StatusOK {
		t.Fatalf("valid session: %d", got)
	}

	forged := *c
	forged.Value = "9999999999" + c.Value[strings.Index(c.Value, "."):]
	if got := withCookie(&forged); got != http.StatusUnauthorized {
		t.Fatalf("extended expiry must break the signature: %d", got)
	}
}

func TestLoginLockout(t *testing.T) {
	a := &Auth{password: []byte("secreto")}
	now := time.Now()
	for range maxFailures {
		a.check("nope", now)
	}
	if err := a.check("secreto", now); !errors.Is(err, errTooMany) {
		t.Fatalf("locked: %v, want errTooMany", err)
	}
	if err := a.check("secreto", now.Add(lockout)); err != nil {
		t.Fatalf("after the lockout: %v", err)
	}
}

func TestPasswordChangeRevokesSessions(t *testing.T) {
	store := newStore(t)
	a1, _ := NewAuth(store, "uno")
	a2, _ := NewAuth(store, "dos")
	req := httptest.NewRequest("GET", "/api/reminders", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: a1.sign(time.Now().Add(time.Hour).Unix())})
	if !a1.valid(req, time.Now()) || a2.valid(req, time.Now()) {
		t.Fatal("a session must only be valid under the password that issued it")
	}
}

func TestNoticeStatus(t *testing.T) {
	at := func(hhmm string) time.Time { p, _ := time.Parse("15:04", hhmm); return p }
	n := Notice{Reminder: Reminder{Active: true}, Time: "08:00"}
	paused := Notice{Reminder: Reminder{Active: false}, Time: "08:00"}
	cases := []struct {
		name   string
		n      Notice
		s      SentInfo
		sent   bool
		now    string
		expect string
	}{
		{"before its time", n, SentInfo{}, false, "07:00", "pending"},
		{"within grace", n, SentInfo{}, false, "08:40", "pending"},
		{"grace passed (R11)", n, SentInfo{}, false, "09:30", "missed"},
		{"sent", n, SentInfo{Result: "ok"}, true, "09:30", "sent"},
		{"failed", n, SentInfo{Result: "falló: telegram"}, true, "09:30", "failed"},
		{"paused", paused, SentInfo{}, false, "07:00", "paused"},
	}
	for _, c := range cases {
		if got := noticeStatus(c.n, c.s, c.sent, at(c.now)); got != c.expect {
			t.Errorf("%s: got %q, want %q", c.name, got, c.expect)
		}
	}
}

func TestRedactHidesSecrets(t *testing.T) {
	err := &url.Error{Op: "Post", URL: "https://api.telegram.org/bot123:SECRET/sendMessage", Err: errors.New("dial tcp: timeout")}
	if got := redact(err).Error(); strings.Contains(got, "SECRET") {
		t.Fatalf("token leaked: %q", got)
	}
}

func TestFromAddressAddsDisplayName(t *testing.T) {
	cases := []struct{ raw, header, address string }{
		{"alex@example.com", `"Remi" <alex@example.com>`, "alex@example.com"},
		{"Recordatorios <alex@example.com>", `"Recordatorios" <alex@example.com>`, "alex@example.com"},
	}
	for _, c := range cases {
		header, address, err := fromAddress(c.raw)
		if err != nil || header != c.header || address != c.address {
			t.Errorf("fromAddress(%q) = %q, %q, %v", c.raw, header, address, err)
		}
	}
	if _, _, err := fromAddress("no es un correo"); err == nil {
		t.Error("want an error for an invalid address")
	}
}
