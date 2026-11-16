package repository

import (
	"context"
	"errors"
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

func TestReminderRequeueClearsMarkerAndRejectsTerminalBookings(t *testing.T) {
	f := newReminderFixture(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	id := f.book(t, now.Add(time.Hour), models.AppointmentPending)
	if err := f.repo.MarkReminded(ctx, id, now); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.QueueReminder(ctx, id, now); err != nil {
		t.Fatal(err)
	}
	s, err := f.repo.GetReminderState(ctx, id)
	if err != nil || s.RemindedAt != nil {
		t.Fatalf("marker: %+v %v", s, err)
	}
	if err := f.repo.UpdateStatus(ctx, id, models.AppointmentCancelled); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.QueueReminder(ctx, id, now); err == nil {
		t.Fatal("cancelled reminder queued")
	}
}

func TestReminderAttemptsCancelAndCascade(t *testing.T) {
	f := newReminderFixture(t)
	ctx := context.Background()
	now := time.Now().UTC()
	id := f.book(t, now.Add(time.Hour), models.AppointmentPending)
	if err := f.repo.RecordReminderAttempt(ctx, models.ReminderAttempt{AppointmentID: id, StartsAt: now, AttemptedAt: now}); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := f.repo.GetReminderAttempts(cancelled, id, models.Page{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := f.repo.DeleteAppointmentById(ctx, id); err != nil {
		t.Fatal(err)
	}
	items, err := f.repo.GetReminderAttempts(ctx, id, models.Page{})
	if err != nil || len(items) != 0 {
		t.Fatalf("cascade: %+v %v", items, err)
	}
}

func TestLastReminderAttemptUsesInsertionOrderAcrossTimestampPrecision(t *testing.T) {
	f := newReminderFixture(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	id := f.book(t, now.Add(time.Hour), models.AppointmentPending)
	for _, at := range []time.Time{now, now.Add(time.Millisecond)} {
		if err := f.repo.RecordReminderAttempt(ctx, models.ReminderAttempt{AppointmentID: id, StartsAt: now.Add(time.Hour), AttemptedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	s, err := f.repo.GetReminderState(ctx, id)
	if err != nil || s.LastAttemptAt == nil || !s.LastAttemptAt.Equal(now.Add(time.Millisecond)) {
		t.Fatalf("latest attempt: %+v %v", s, err)
	}
}
