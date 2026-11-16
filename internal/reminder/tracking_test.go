package reminder

import (
	"context"
	"errors"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

type trackingSender struct{ err error }

func (n trackingSender) Notify(context.Context, models.Reminder) error { return n.err }

type attemptRecorderStub struct {
	attempts []models.ReminderAttempt
	err      error
}

func (r *attemptRecorderStub) RecordReminderAttempt(_ context.Context, a models.ReminderAttempt) error {
	r.attempts = append(r.attempts, a)
	return r.err
}

func TestTrackingNotifierRecordsFailuresAndPropagatesRecorderErrors(t *testing.T) {
	for _, sendErr := range []error{nil, errors.New("delivery failed")} {
		recorder := &attemptRecorderStub{}
		n := NewTrackingNotifier(trackingSender{err: sendErr}, recorder)
		err := n.Notify(context.Background(), reminderFor(7))
		if len(recorder.attempts) != 1 || recorder.attempts[0].Delivered != (sendErr == nil) || !errors.Is(err, sendErr) {
			t.Fatalf("tracking: %+v %v", recorder.attempts, err)
		}
	}
	storage := errors.New("storage")
	n := NewTrackingNotifier(trackingSender{}, &attemptRecorderStub{err: storage})
	if err := n.Notify(context.Background(), reminderFor(7)); !errors.Is(err, storage) {
		t.Fatal(err)
	}
}
