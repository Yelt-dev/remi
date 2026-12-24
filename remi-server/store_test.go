package main

import (
	"path/filepath"
	"testing"
	"time"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(filepath.Join(t.TempDir(), "remi.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	return s
}

func validReminder() Reminder {
	return Reminder{Kind: "medicamento", Subject: "Ibuprofeno", Date: "2027-01-01", Times: []string{"20:00", "08:00"},
		Repeat: "daily", Active: true}
}

func TestMigrationsAreIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "remi.db")
	for range 2 { // reopening must not re-run migrations
		s, err := OpenStore(path)
		if err != nil {
			t.Fatal(err)
		}
		var v int
		s.db.QueryRow(`PRAGMA user_version`).Scan(&v)
		if v != len(migrations) {
			t.Fatalf("user_version = %d, want %d", v, len(migrations))
		}
		s.db.Close()
	}
}

func TestSaveRoundTrip(t *testing.T) {
	s := newStore(t)
	r := validReminder()
	if err := r.Normalize(); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(&r); err != nil {
		t.Fatal(err)
	}
	got, found, err := s.Get(r.ID)
	if err != nil || !found {
		t.Fatalf("Get: found=%v err=%v", found, err)
	}
	if got.Times[0] != "08:00" || got.Times[1] != "20:00" {
		t.Errorf("times not normalized and sorted: %v", got.Times)
	}
	if _, found, _ := s.Get(9999); found {
		t.Error("missing reminder reported as found")
	}
}

func TestMarkSentIsAtMostOnce(t *testing.T) {
	s := newStore(t)
	r := validReminder()
	r.Normalize()
	s.Save(&r)
	d, now := day("2027-02-01"), time.Now()
	first, err := s.MarkSent(r.ID, d, "08:00", now)
	if err != nil || !first {
		t.Fatalf("first claim: %v %v", first, err)
	}
	if again, _ := s.MarkSent(r.ID, d, "08:00", now); again {
		t.Fatal("the same notice was claimed twice (R10)")
	}
	if other, _ := s.MarkSent(r.ID, d, "20:00", now); !other {
		t.Fatal("a different time slot must be claimable")
	}
}

func TestDeleteCascadesSentLog(t *testing.T) {
	s := newStore(t)
	r := validReminder()
	r.Normalize()
	s.Save(&r)
	s.MarkSent(r.ID, day("2027-02-01"), "08:00", time.Now())
	if err := s.Delete(r.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM sent`).Scan(&n)
	if n != 0 {
		t.Fatalf("sent rows left after delete: %d", n)
	}
}

func TestNormalize(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Reminder)
		wantErr bool
	}{
		{"valid", func(*Reminder) {}, false},
		{"unknown kind", func(r *Reminder) { r.Kind = "nope" }, true},
		{"required subject missing", func(r *Reminder) { r.Subject = "  " }, true},
		{"bad time", func(r *Reminder) { r.Times = []string{"25:00"} }, true},
		{"no times", func(r *Reminder) { r.Times = nil }, true},
		{"end before start", func(r *Reminder) { r.EndDate = "2026-12-31" }, true},
		{"bad repeat", func(r *Reminder) { r.Repeat = "hourly" }, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := validReminder()
			c.mutate(&r)
			if err := r.Normalize(); (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}

	t.Run("drops fields that don't apply", func(t *testing.T) {
		r := validReminder()
		r.Amount, r.Before, r.Weekdays, r.Channels = "$10", []int{7}, []int{1}, []string{"telegram", "fax"}
		r.Normalize()
		if r.Amount != "" || len(r.Before) != 1 || r.Before[0] != 0 || len(r.Weekdays) != 0 {
			t.Errorf("amount/before/weekdays not dropped: %+v", r)
		}
		if len(r.Channels) != 1 || r.Channels[0] != "telegram" {
			t.Errorf("unknown channel kept: %v", r.Channels)
		}
	})
}
