package main

import (
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestOccursOn(t *testing.T) {
	cases := []struct {
		name string
		r    Reminder
		date string
		want bool
	}{
		{"one-off on its day", Reminder{Date: "2027-01-10", Repeat: "none"}, "2027-01-10", true},
		{"one-off never repeats", Reminder{Date: "2027-01-10", Repeat: "none"}, "2028-01-10", false},
		{"nothing before start (R6)", Reminder{Date: "2027-01-10", Repeat: "daily"}, "2027-01-09", false},
		{"daily", Reminder{Date: "2027-01-10", Repeat: "daily"}, "2027-03-01", true},
		{"weekly defaults to start weekday", Reminder{Date: "2026-12-21", Repeat: "weekly"}, "2026-12-28", true},
		{"weekly picked days: Thursday", Reminder{Date: "2026-12-21", Repeat: "weekly", Weekdays: []int{1, 4}}, "2026-12-24", true},
		{"weekly picked days: Friday", Reminder{Date: "2026-12-21", Repeat: "weekly", Weekdays: []int{1, 4}}, "2026-12-25", false},
		{"monthly 31st clamps to Feb 28 (R5)", Reminder{Date: "2026-01-31", Repeat: "monthly"}, "2027-02-28", true},
		{"monthly 31st clamps to Apr 30 (R5)", Reminder{Date: "2026-01-31", Repeat: "monthly"}, "2027-04-30", true},
		{"monthly other day", Reminder{Date: "2026-01-20", Repeat: "monthly"}, "2027-02-19", false},
		{"yearly", Reminder{Date: "1965-05-10", Repeat: "yearly"}, "2027-05-10", true},
		{"Feb 29 in a common year (R5)", Reminder{Date: "2024-02-29", Repeat: "yearly"}, "2027-02-28", true},
		{"Feb 29 in a leap year", Reminder{Date: "2024-02-29", Repeat: "yearly"}, "2028-02-29", true},
		{"end date still fires (R7)", Reminder{Date: "2027-01-01", EndDate: "2027-01-21", Repeat: "daily"}, "2027-01-21", true},
		{"nothing after end date (R7)", Reminder{Date: "2027-01-01", EndDate: "2027-01-21", Repeat: "daily"}, "2027-01-22", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.r.OccursOn(day(c.date)); got != c.want {
				t.Errorf("OccursOn(%s) = %v, want %v", c.date, got, c.want)
			}
		})
	}
}

func TestDue(t *testing.T) {
	list := []Reminder{
		{ID: 1, Date: "2027-01-01", Repeat: "daily", Times: []string{"08:00", "16:00"}, Active: true},
		{ID: 2, Date: "2027-01-01", Repeat: "daily", Times: []string{"20:00"}, Active: true},                        // not yet
		{ID: 3, Date: "2027-01-01", Repeat: "daily", Times: []string{"08:00"}, Active: false},                       // paused (R3)
		{ID: 4, Date: "2027-01-01", Repeat: "daily", Times: []string{"06:00"}, Active: true},                        // outside grace (R11)
		{ID: 5, Date: "2027-01-01", EndDate: "2027-01-21", Repeat: "daily", Times: []string{"08:00"}, Active: true}, // already ended
	}
	now := time.Date(2027, 2, 1, 8, 30, 0, 0, time.Local)
	got := Due(list, now, time.Hour)
	if len(got) != 1 || got[0].Reminder.ID != 1 || got[0].Time != "08:00" {
		t.Fatalf("unexpected due notices: %+v", got)
	}
}

func TestNoticesBefore(t *testing.T) {
	pago := Reminder{ID: 1, Kind: "pago", Date: "2027-01-20", Repeat: "monthly", Before: []int{3, 1, 0}}
	for date, want := range map[string]int{"2027-02-17": 3, "2027-02-19": 1, "2027-02-20": 0} {
		got := Notices([]Reminder{pago}, day(date))
		if len(got) != 1 || got[0].DaysBefore != want {
			t.Errorf("%s: got %+v, want one notice %d days before", date, got, want)
		}
	}
	if got := Notices([]Reminder{pago}, day("2027-02-18")); len(got) != 0 {
		t.Errorf("Feb 18 should be silent, got %+v", got)
	}
}

func TestNoticesOnePerDay(t *testing.T) {
	// Daily repeat with 0 and 1 day before would hit every day twice; R14 keeps one.
	r := Reminder{Date: "2027-01-01", Repeat: "daily", Before: []int{1, 0}}
	if got := Notices([]Reminder{r}, day("2027-03-03")); len(got) != 1 || got[0].DaysBefore != 1 {
		t.Fatalf("want a single notice (largest offset wins), got %+v", got)
	}
}

func TestCompose(t *testing.T) {
	d := day("2027-05-09")
	cases := []struct {
		r    Reminder
		days int
		want string
	}{
		{Reminder{Kind: "tarea", Subject: "sacar la basura"}, 0, "🧹 Alex, no olvides sacar la basura hoy."},
		{Reminder{Kind: "ejercicio", Subject: "pecho y tríceps"}, 0, "💪 Alex, ¿ya entrenaste pecho y tríceps hoy?"},
		{Reminder{Kind: "ejercicio"}, 0, "💪 Alex, ¿ya hiciste ejercicio hoy?"},
		{Reminder{Kind: "medicamento", Subject: "Ibuprofeno"}, 0, "💊 Alex, ¿ya tomaste tu Ibuprofeno?"},
		{Reminder{Kind: "llamada", Subject: "mamá"}, 0, "📞 Alex, ¿ya llamaste a mamá hoy?"},
		{Reminder{Kind: "pago", Subject: "internet", Amount: "$450"}, 1, "💸 Alex, no olvides pagar tu internet mañana ($450)."},
		{Reminder{Kind: "pago", Subject: "internet"}, 0, "💸 Alex, hoy toca pagar tu internet."},
		{Reminder{Kind: "cumpleanos", Subject: "mamá", Date: "1965-05-10"}, 1, "🎂 Alex, el cumpleaños de mamá es mañana, cumple 62."},
		{Reminder{Kind: "cumpleanos", Subject: "mamá", Date: "1965-05-09"}, 0, "🎂 Alex, hoy es el cumpleaños de mamá, cumple 62. ¡No olvides felicitarle!"},
		{Reminder{Kind: "cumpleanos", Subject: "Leo", Date: "2027-05-09"}, 0, "🎂 Alex, hoy es el cumpleaños de Leo. ¡No olvides felicitarle!"}, // no age (R8)
		{Reminder{Kind: "aniversario", Subject: "Ana", Date: "2020-05-16"}, 7, "💞 Alex, tu aniversario con Ana es en 7 días (16/05) (7 años)."},
		{Reminder{Kind: "aniversario", Date: "2026-05-09"}, 0, "💞 Alex, hoy es tu aniversario (1 año)."},
		{Reminder{Kind: "ahorro", Amount: "$500"}, 0, "🐷 Alex, hoy toca apartar tu ahorro ($500)."},
		{Reminder{Kind: "otro", Subject: "revisar el aceite"}, 3, "🔔 Alex, en 3 días (12/05): revisar el aceite."},
	}
	for _, c := range cases {
		if got := c.r.Compose("Alex", c.days, d); got != c.want {
			t.Errorf("got  %q\nwant %q", got, c.want)
		}
	}
	if got := (Reminder{Kind: "llamada", Subject: "mamá"}).Compose("", 0, d); got != "📞 ¿Ya llamaste a mamá hoy?" {
		t.Errorf("without a name (R19): %q", got)
	}
}
