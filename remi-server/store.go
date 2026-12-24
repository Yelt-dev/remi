package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

var Repeats = []string{"none", "daily", "weekly", "monthly", "yearly"}

const maxTextLen = 120

type Reminder struct {
	ID       int64    `json:"id"`
	Kind     string   `json:"kind"`     // see Kinds
	Subject  string   `json:"subject"`  // what / who: "sacar la basura", "mamá", "internet"
	Amount   string   `json:"amount"`   // optional free-text amount: "$450"
	Date     string   `json:"date"`     // event or start date, YYYY-MM-DD
	EndDate  string   `json:"end_date"` // last day it fires; "" = never ends
	Times    []string `json:"times"`    // send times HH:MM (several, e.g. a pill every 8 h)
	Repeat   string   `json:"repeat"`   // none, daily, weekly, monthly, yearly
	Weekdays []int    `json:"weekdays"` // weekly only: 0=Sunday … 6=Saturday (empty = start date's weekday)
	Before   []int    `json:"before"`   // days of advance notice; 0 = on the day
	Channels []string `json:"channels"` // empty = every configured channel
	Active   bool     `json:"active"`
}

// migrations are applied in order and tracked with PRAGMA user_version.
// Never edit an applied migration: append a new one.
var migrations = []string{
	// 1: initial schema
	`CREATE TABLE reminders (
		id INTEGER PRIMARY KEY,
		kind TEXT NOT NULL,
		subject TEXT NOT NULL,
		amount TEXT NOT NULL,
		date TEXT NOT NULL,
		end_date TEXT NOT NULL,
		times TEXT NOT NULL,     -- JSON array
		repeat TEXT NOT NULL,
		weekdays TEXT NOT NULL,  -- JSON array
		before TEXT NOT NULL,    -- JSON array
		channels TEXT NOT NULL,  -- JSON array
		active INTEGER NOT NULL
	);
	-- One row per notice sent: guarantees at-most-once delivery (R10) and feeds the "Hoy" panel.
	CREATE TABLE sent (
		reminder_id INTEGER NOT NULL REFERENCES reminders(id) ON DELETE CASCADE,
		date TEXT NOT NULL,
		time TEXT NOT NULL,      -- scheduled time of the notice
		sent_at TEXT NOT NULL,   -- actual time it went out
		result TEXT NOT NULL,
		PRIMARY KEY (reminder_id, date, time)
	);
	CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);`,
}

type Store struct{ db *sql.DB }

func OpenStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// A single connection serializes writes; plenty for a single-user app and
	// sidesteps SQLITE_BUSY between the scheduler and HTTP handlers.
	db.SetMaxOpenConns(1)
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db}, nil
}

func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		// PRAGMA doesn't take bound parameters; i+1 is an int we control.
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

const reminderColumns = `id, kind, subject, amount, date, end_date, times, repeat, weekdays, before, channels, active`

type scanner interface{ Scan(dest ...any) error }

func scanReminder(row scanner) (Reminder, error) {
	var r Reminder
	var times, weekdays, before, channels string
	err := row.Scan(&r.ID, &r.Kind, &r.Subject, &r.Amount, &r.Date, &r.EndDate, &times, &r.Repeat, &weekdays, &before, &channels, &r.Active)
	if err != nil {
		return r, err
	}
	for _, f := range []struct {
		raw string
		dst any
	}{{times, &r.Times}, {weekdays, &r.Weekdays}, {before, &r.Before}, {channels, &r.Channels}} {
		if err := json.Unmarshal([]byte(f.raw), f.dst); err != nil {
			return r, fmt.Errorf("reminder %d: %w", r.ID, err)
		}
	}
	return r, nil
}

func (s *Store) All() ([]Reminder, error) {
	rows, err := s.db.Query(`SELECT ` + reminderColumns + ` FROM reminders ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Reminder{}
	for rows.Next() {
		r, err := scanReminder(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// Get returns the reminder and whether it exists.
func (s *Store) Get(id int64) (Reminder, bool, error) {
	r, err := scanReminder(s.db.QueryRow(`SELECT `+reminderColumns+` FROM reminders WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return r, false, nil
	}
	return r, err == nil, err
}

// Normalize validates and cleans up a reminder coming from the web.
// Error messages are user-facing, hence Spanish.
func (r *Reminder) Normalize() error {
	k, ok := kindByID(r.Kind)
	if !ok {
		return errors.New("tipo inválido")
	}
	r.Subject, r.Amount = strings.TrimSpace(r.Subject), strings.TrimSpace(r.Amount)
	if k.Required && r.Subject == "" {
		return fmt.Errorf("falta completar «%s»", k.Subject)
	}
	if utf8.RuneCountInString(r.Subject) > maxTextLen || utf8.RuneCountInString(r.Amount) > 30 {
		return errors.New("el texto es demasiado largo")
	}
	if !k.Amount {
		r.Amount = ""
	}
	start, err := time.Parse(time.DateOnly, r.Date)
	if err != nil {
		return errors.New("fecha inválida")
	}
	if !slices.Contains(Repeats, r.Repeat) {
		return errors.New("repetición inválida")
	}
	if r.Repeat == "none" {
		r.EndDate = "" // R7: a one-off has no end date
	}
	if r.EndDate != "" {
		end, err := time.Parse(time.DateOnly, r.EndDate)
		if err != nil {
			return errors.New("fecha de fin inválida")
		}
		if end.Before(start) {
			return errors.New("la fecha de fin es anterior a la de inicio")
		}
	}
	times := make([]string, 0, len(r.Times))
	for _, t := range r.Times {
		parsed, err := time.Parse("15:04", strings.TrimSpace(t))
		if err != nil {
			return errors.New("hora inválida, usa HH:MM")
		}
		times = append(times, parsed.Format("15:04"))
	}
	slices.Sort(times)
	r.Times = slices.Compact(times)
	if len(r.Times) == 0 || len(r.Times) > 12 {
		return errors.New("elige entre 1 y 12 horas")
	}
	r.Weekdays = uniqueInts(r.Weekdays, func(n int) bool { return n >= 0 && n <= 6 })
	if r.Repeat != "weekly" {
		r.Weekdays = []int{}
	}
	// R13: advance notice only makes sense for one-off events, not daily/weekly habits.
	if !k.Before || r.Repeat == "daily" || r.Repeat == "weekly" {
		r.Before = []int{0}
	}
	r.Before = uniqueInts(r.Before, func(n int) bool { return n >= 0 && n <= 60 })
	slices.Reverse(r.Before) // largest first: R14 picks it when two land on the same day
	if len(r.Before) == 0 {
		r.Before = []int{0}
	}
	r.Channels = slices.DeleteFunc(slices.Clone(r.Channels), func(c string) bool { return senders[c] == nil })
	if r.Channels == nil {
		r.Channels = []string{}
	}
	return nil
}

func uniqueInts(in []int, keep func(int) bool) []int {
	out := slices.DeleteFunc(slices.Clone(in), func(n int) bool { return !keep(n) })
	slices.Sort(out)
	out = slices.Compact(out)
	if out == nil {
		return []int{}
	}
	return out
}

func (s *Store) Save(r *Reminder) error {
	encode := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	args := []any{r.Kind, r.Subject, r.Amount, r.Date, r.EndDate, encode(r.Times), r.Repeat,
		encode(r.Weekdays), encode(r.Before), encode(r.Channels), r.Active}
	if r.ID == 0 {
		res, err := s.db.Exec(`INSERT INTO reminders (kind, subject, amount, date, end_date, times, repeat, weekdays, before, channels, active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, args...)
		if err != nil {
			return err
		}
		r.ID, err = res.LastInsertId()
		return err
	}
	res, err := s.db.Exec(`UPDATE reminders SET kind = ?, subject = ?, amount = ?, date = ?, end_date = ?, times = ?, repeat = ?,
		weekdays = ?, before = ?, channels = ?, active = ? WHERE id = ?`, append(args, r.ID)...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a reminder; its sent log goes with it (ON DELETE CASCADE).
func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM reminders WHERE id = ?`, id)
	return err
}

type SentInfo struct {
	At     string `json:"at"`
	Result string `json:"result"`
}

type sentKey struct {
	ID   int64
	Time string
}

func (s *Store) SentOn(day time.Time) (map[sentKey]SentInfo, error) {
	rows, err := s.db.Query(`SELECT reminder_id, time, sent_at, result FROM sent WHERE date = ?`, day.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[sentKey]SentInfo{}
	for rows.Next() {
		var k sentKey
		var info SentInfo
		if err := rows.Scan(&k.ID, &k.Time, &info.At, &info.Result); err != nil {
			return nil, err
		}
		out[k] = info
	}
	return out, rows.Err()
}

// MarkSent claims a notice before sending it; false means it was already claimed.
// Claiming first is what makes delivery at-most-once (R10).
func (s *Store) MarkSent(id int64, day time.Time, slot string, at time.Time) (bool, error) {
	res, err := s.db.Exec(`INSERT OR IGNORE INTO sent (reminder_id, date, time, sent_at, result) VALUES (?, ?, ?, ?, '')`,
		id, day.Format(time.DateOnly), slot, at.Format("15:04"))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

func (s *Store) SetSentResult(id int64, day time.Time, slot, result string) error {
	_, err := s.db.Exec(`UPDATE sent SET result = ? WHERE reminder_id = ? AND date = ? AND time = ?`,
		result, id, day.Format(time.DateOnly), slot)
	return err
}

// PruneSent drops log rows older than the cutoff: only today's matter for
// idempotency, the rest is just recent history.
func (s *Store) PruneSent(cutoff time.Time) error {
	_, err := s.db.Exec(`DELETE FROM sent WHERE date < ?`, cutoff.Format(time.DateOnly))
	return err
}

func (s *Store) Setting(key string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}
