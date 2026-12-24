package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Single-user login with a stateless session cookie (see docs/ARCHITECTURE.md).
//
// The cookie is "expiry.signature", signed with HMAC-SHA256 under a key derived
// from a random secret stored in settings and from the password itself, so
// changing REMI_PASSWORD invalidates every session at once.

const (
	sessionCookie = "remi_session"
	sessionTTL    = 30 * 24 * time.Hour
	maxFailures   = 5
	lockout       = time.Minute
)

type Auth struct {
	password []byte
	key      []byte

	mu       sync.Mutex
	failures int
	lockedAt time.Time
}

// NewAuth returns an Auth; with an empty password every request is allowed.
func NewAuth(s *Store, password string) (*Auth, error) {
	a := &Auth{password: []byte(password)}
	if password == "" {
		return a, nil
	}
	secret, err := s.Setting("session_secret")
	if err != nil {
		return nil, err
	}
	if secret == "" {
		b := make([]byte, 32)
		rand.Read(b)
		secret = hex.EncodeToString(b)
		if err := s.SetSetting("session_secret", secret); err != nil {
			return nil, err
		}
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(a.password)
	a.key = mac.Sum(nil)
	return a, nil
}

func (a *Auth) required() bool { return len(a.password) > 0 }

func (a *Auth) sign(expiry int64) string {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte(strconv.FormatInt(expiry, 10)))
	return strconv.FormatInt(expiry, 10) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (a *Auth) valid(r *http.Request, now time.Time) bool {
	if !a.required() {
		return true
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	exp, _, ok := strings.Cut(c.Value, ".")
	expiry, err := strconv.ParseInt(exp, 10, 64)
	if !ok || err != nil || now.Unix() > expiry {
		return false
	}
	return hmac.Equal([]byte(c.Value), []byte(a.sign(expiry)))
}

// check compares the password in constant time and applies the lockout:
// after maxFailures wrong attempts in a row, logins are refused for a minute.
// It is global on purpose: behind Caddy every client has the proxy's IP.
func (a *Auth) check(password string, now time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.failures >= maxFailures && now.Sub(a.lockedAt) < lockout {
		return errTooMany
	}
	if subtle.ConstantTimeCompare([]byte(password), a.password) != 1 {
		a.failures++
		if a.failures >= maxFailures {
			a.lockedAt = now
		}
		return errBadPassword
	}
	a.failures = 0
	return nil
}

var (
	errBadPassword = errors.New("Contraseña incorrecta")
	errTooMany     = errors.New("Demasiados intentos, espera un minuto")
)

func (a *Auth) setCookie(w http.ResponseWriter, r *http.Request, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		// Caddy terminates TLS, so the scheme comes from the proxy header.
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
}

// protect guards the API; the static web is public (it holds no data) so the
// login screen can load.
func (a *Auth) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.valid(r, time.Now()) {
			writeErr(w, http.StatusUnauthorized, errors.New("Inicia sesión"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *Auth) session(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"required": a.required(), "authenticated": a.valid(r, time.Now())})
}

func (a *Auth) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if !a.required() {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	now := time.Now()
	if err := a.check(in.Password, now); err != nil {
		status := http.StatusUnauthorized
		if errors.Is(err, errTooMany) {
			status = http.StatusTooManyRequests
		}
		writeErr(w, status, err)
		return
	}
	expires := now.Add(sessionTTL)
	a.setCookie(w, r, a.sign(expires.Unix()), expires)
	w.WriteHeader(http.StatusNoContent)
}

func (a *Auth) logout(w http.ResponseWriter, r *http.Request) {
	a.setCookie(w, r, "", time.Unix(0, 0))
	w.WriteHeader(http.StatusNoContent)
}
