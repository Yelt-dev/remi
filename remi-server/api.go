package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type App struct {
	store *Store
	auth  *Auth
}

const maxBody = 64 << 10 // reminders are tiny; reject anything bigger

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeErr sends a user-facing error. 5xx details are logged, not returned.
func writeErr(w http.ResponseWriter, status int, err error) {
	msg := err.Error()
	if status >= 500 {
		slog.Error("request failed", "err", err)
		msg = "error interno"
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return errors.New("JSON inválido")
	}
	return nil
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (a *App) name() string {
	n, err := a.store.Setting("name")
	if err != nil {
		slog.Error("read setting", "err", err)
	}
	return n
}

func (a *App) config(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"channels": channelOrder, "configured": ConfiguredChannels(), "kinds": Kinds, "name": a.name(),
	})
}

func (a *App) saveSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := decode(w, r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	name := strings.TrimSpace(body.Name)
	if utf8.RuneCountInString(name) > 40 {
		writeErr(w, http.StatusBadRequest, errors.New("el nombre es demasiado largo"))
		return
	}
	if err := a.store.SetSetting("name", name); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) listReminders(w http.ResponseWriter, _ *http.Request) {
	list, err := a.store.All()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// saveReminder handles both POST /api/reminders and PUT /api/reminders/{id}.
func (a *App) saveReminder(w http.ResponseWriter, r *http.Request) {
	var rem Reminder
	if err := decode(w, r, &rem); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rem.ID = 0
	if r.Method == http.MethodPut {
		id, ok := pathID(r)
		if !ok {
			writeErr(w, http.StatusNotFound, errNotFound)
			return
		}
		rem.ID = id
	}
	if err := rem.Normalize(); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := a.store.Save(&rem); errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	status := http.StatusOK
	if r.Method == http.MethodPost {
		status = http.StatusCreated
	}
	writeJSON(w, status, rem)
}

func (a *App) deleteReminder(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	if err := a.store.Delete(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sendNow delivers a reminder immediately ("Enviar ahora" in the UI). It does
// not touch the sent log, so the scheduled notice still goes out.
func (a *App) sendNow(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	rem, found, err := a.store.Get(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if !found {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	writeJSON(w, http.StatusOK, Send(rem, rem.Compose(a.name(), 0, today())))
}

// preview returns the messages a reminder would produce, without saving it.
// The UI calls this so message templates live in one place: the backend.
func (a *App) preview(w http.ResponseWriter, r *http.Request) {
	var rem Reminder
	if err := decode(w, r, &rem); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if _, ok := kindByID(rem.Kind); !ok {
		writeErr(w, http.StatusBadRequest, errors.New("tipo inválido"))
		return
	}
	if _, err := time.Parse(time.DateOnly, rem.Date); err != nil {
		rem.Date = today().Format(time.DateOnly)
	}
	rem.EndDate = "" // the preview only needs the next occurrence
	if len(rem.Before) == 0 {
		rem.Before = []int{0}
	}
	// Use the next real occurrence so ages and dates read correctly.
	event := today()
	for i := 0; i < 400 && !rem.OccursOn(event); i++ {
		event = event.AddDate(0, 0, 1)
	}
	name := a.name()
	out := []string{}
	for _, n := range rem.Before {
		out = append(out, rem.Compose(name, n, event.AddDate(0, 0, -n)))
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) events(w http.ResponseWriter, r *http.Request) {
	start, err1 := time.Parse(time.DateOnly, r.URL.Query().Get("start"))
	end, err2 := time.Parse(time.DateOnly, r.URL.Query().Get("end"))
	if err1 != nil || err2 != nil || end.Before(start) || end.Sub(start) > 400*24*time.Hour {
		writeErr(w, http.StatusBadRequest, errors.New("rango inválido"))
		return
	}
	list, err := a.store.All()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	events := []map[string]any{}
	for _, o := range Occurrences(list, start, end) {
		k, _ := kindByID(o.Reminder.Kind)
		events = append(events, map[string]any{
			"id": o.Reminder.ID, "date": o.Date.Format(time.DateOnly), "times": o.Reminder.Times,
			"title": o.Reminder.Title(), "kind": o.Reminder.Kind, "emoji": k.Emoji, "color": k.Color, "active": o.Reminder.Active,
		})
	}
	writeJSON(w, http.StatusOK, events)
}

// todayList feeds the "Hoy" panel: every notice of the day with its delivery status.
func (a *App) todayList(w http.ResponseWriter, _ *http.Request) {
	list, err := a.store.All()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	t := today()
	sent, err := a.store.SentOn(t)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	name, now := a.name(), time.Now()
	out := []map[string]any{}
	for _, n := range Slots(Notices(list, t)) {
		k, _ := kindByID(n.Reminder.Kind)
		s, wasSent := sent[sentKey{n.Reminder.ID, n.Time}]
		item := map[string]any{
			"id": n.Reminder.ID, "time": n.Time, "message": n.Reminder.Compose(name, n.DaysBefore, t),
			"kind": n.Reminder.Kind, "emoji": k.Emoji, "color": k.Color, "active": n.Reminder.Active,
			"status": noticeStatus(n, s, wasSent, now),
		}
		if wasSent {
			item["sent"] = s
		}
		out = append(out, item)
	}
	writeJSON(w, http.StatusOK, out)
}

// noticeStatus is computed here, not in the UI, because only the server knows
// the grace window: a notice whose window has passed will never go out today.
func noticeStatus(n Notice, s SentInfo, wasSent bool, now time.Time) string {
	switch {
	case wasSent && s.Result == "ok":
		return "sent"
	case wasSent:
		return "failed"
	case !n.Reminder.Active:
		return "paused"
	case now.Hour()*60+now.Minute()-minuteOfDay(n.Time) > int(grace.Minutes()):
		return "missed" // the server was down or the reminder was created afterwards
	default:
		return "pending"
	}
}

func (a *App) testChannels(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, SendTest())
}
