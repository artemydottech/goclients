package repository

import (
	"context"
	"testing"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func TestReminderAttemptStateAndHistory(t *testing.T) {
	f := newReminderFixture(t)
	ctx := context.Background()
	now := time.Now().UTC()
	id := f.book(t, now.Add(time.Hour), models.AppointmentPending)
	for _, delivered := range []bool{false, true} {
		if err := f.repo.RecordReminderAttempt(ctx, models.ReminderAttempt{AppointmentID: id, StartsAt: now.Add(time.Hour), AttemptedAt: now, Delivered: delivered}); err != nil {
			t.Fatal(err)
		}
	}
	s, err := f.repo.GetReminderState(ctx, id)
	if err != nil || s.Failed != 1 || s.Delivered != 1 || s.LastAttemptAt == nil || s.RemindedAt != nil {
		t.Fatalf("state: %+v %v", s, err)
	}
	attempts, err := f.repo.GetReminderAttempts(ctx, id, models.Page{Limit: 1})
	if err != nil || len(attempts) != 1 || !attempts[0].Delivered {
		t.Fatalf("attempts: %+v %v", attempts, err)
	}
}
