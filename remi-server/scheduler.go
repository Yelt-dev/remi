package main

import (
	"context"
	"log/slog"
	"time"
)

// grace is how late a missed notice may still go out (R11).
const grace = time.Hour

// keepSent is how long the sent log is kept; only today's rows matter for
// idempotency, the rest is history.
const keepSent = 90 * 24 * time.Hour

// scheduler wakes at the top of every minute and delivers what is due.
// Scanning every reminder each minute is trivial at personal scale and avoids
// maintaining a queue that must be recomputed on every edit.
func (a *App) scheduler(ctx context.Context) {
	lastPrune := ""
	for {
		now := time.Now()
		a.tick(now)
		if day := now.Format(time.DateOnly); day != lastPrune {
			if err := a.store.PruneSent(civil(now).Add(-keepSent)); err != nil {
				slog.Error("prune sent log", "err", err)
			}
			lastPrune = day
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(now.Truncate(time.Minute).Add(time.Minute))):
		}
	}
}

func (a *App) tick(now time.Time) {
	list, err := a.store.All()
	if err != nil {
		slog.Error("scheduler: load reminders", "err", err)
		return
	}
	day, name := civil(now), a.name()
	for _, n := range Due(list, now, grace) {
		r := n.Reminder
		// Claim before sending: a failed send is not retried, but nothing is
		// ever delivered twice (R10).
		claimed, err := a.store.MarkSent(r.ID, day, n.Time, now)
		if err != nil {
			slog.Error("scheduler: claim notice", "id", r.ID, "err", err)
			continue
		}
		if !claimed {
			continue
		}
		res := Send(r, r.Compose(name, n.DaysBefore, day))
		if err := a.store.SetSentResult(r.ID, day, n.Time, Summary(res)); err != nil {
			slog.Error("scheduler: store result", "id", r.ID, "err", err)
		}
		slog.Info("notice delivered", "id", r.ID, "title", r.Title(), "slot", n.Time, "result", Summary(res))
	}
}
