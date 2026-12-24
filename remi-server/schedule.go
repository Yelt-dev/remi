package main

import (
	"slices"
	"strings"
	"time"
)

// Days are handled as civil dates pinned to UTC midnight, so adding days is
// never skewed by daylight-saving changes in the server's zone.
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func today() time.Time { return civil(time.Now()) }

// clamp returns a valid date even when the day doesn't exist in that month
// (R5): the 31st falls on the 30th in April, Feb 29 on Feb 28 in common years.
func clamp(year int, month time.Month, day int) time.Time {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(year, month, min(day, last), 0, 0, 0, 0, time.UTC)
}

func (r Reminder) start() time.Time {
	t, _ := time.Parse(time.DateOnly, r.Date)
	return t
}

func minuteOfDay(hhmm string) int {
	t, _ := time.Parse("15:04", hhmm)
	return t.Hour()*60 + t.Minute()
}

// OccursOn reports whether the reminder's event falls on day d (R4–R7).
func (r Reminder) OccursOn(d time.Time) bool {
	a := r.start()
	if d.Before(a) {
		return false // R6
	}
	if r.EndDate != "" {
		if end, err := time.Parse(time.DateOnly, r.EndDate); err == nil && d.After(end) {
			return false // R7: the end date itself still fires
		}
	}
	switch r.Repeat {
	case "none":
		return d.Equal(a)
	case "daily":
		return true
	case "weekly":
		if len(r.Weekdays) == 0 {
			return d.Weekday() == a.Weekday()
		}
		return slices.Contains(r.Weekdays, int(d.Weekday()))
	case "monthly":
		return d.Equal(clamp(d.Year(), d.Month(), a.Day()))
	case "yearly":
		return d.Equal(clamp(d.Year(), a.Month(), a.Day()))
	}
	return false
}

type Occurrence struct {
	Date     time.Time
	Reminder Reminder
}

// Occurrences lists every event between start and end, both inclusive.
// O(days × reminders): fine for a personal app with a 400-day cap per query.
func Occurrences(list []Reminder, start, end time.Time) []Occurrence {
	var out []Occurrence
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		for _, r := range list {
			if r.OccursOn(d) {
				out = append(out, Occurrence{d, r})
			}
		}
	}
	return out
}

type Notice struct {
	Reminder   Reminder
	DaysBefore int    // 0 = the event is today
	Time       string // notice time; filled in by Slots, one per reminder time
}

// Notices returns what has to be announced on day: the event itself or an
// advance notice ("mañana", "en 7 días").
func Notices(list []Reminder, day time.Time) []Notice {
	var out []Notice
	for _, r := range list {
		before := r.Before
		if len(before) == 0 {
			before = []int{0}
		}
		for _, n := range before {
			if r.OccursOn(day.AddDate(0, 0, n)) {
				out = append(out, Notice{Reminder: r, DaysBefore: n})
				break // R14: at most one notice per reminder and day
			}
		}
	}
	return out
}

// Slots expands each notice into one per reminder time, sorted by time.
func Slots(notices []Notice) []Notice {
	var out []Notice
	for _, n := range notices {
		for _, t := range n.Reminder.Times {
			n.Time = t
			out = append(out, n)
		}
	}
	slices.SortStableFunc(out, func(a, b Notice) int { return strings.Compare(a.Time, b.Time) })
	return out
}

// Due returns today's active notices whose time has come, within the grace
// window (R11): after downtime they still go out late, but a reminder created
// at 15:00 for 08:00 doesn't fire right away.
func Due(list []Reminder, now time.Time, grace time.Duration) []Notice {
	minute := now.Hour()*60 + now.Minute()
	var out []Notice
	for _, n := range Slots(Notices(list, civil(now))) {
		m := minuteOfDay(n.Time)
		if n.Reminder.Active && m <= minute && minute-m <= int(grace.Minutes()) {
			out = append(out, n)
		}
	}
	return out
}
