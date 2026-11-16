package reminder

import (
	"context"
	"errors"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

type AttemptRecorder interface {
	RecordReminderAttempt(context.Context, models.ReminderAttempt) error
}

type TrackingNotifier struct {
	next     Notifier
	recorder AttemptRecorder
	now      func() time.Time
}

func NewTrackingNotifier(n Notifier, r AttemptRecorder) *TrackingNotifier {
	return &TrackingNotifier{next: n, recorder: r, now: time.Now}
}

func (n *TrackingNotifier) Notify(ctx context.Context, r models.Reminder) error {
	err := n.next.Notify(ctx, r)
	recordErr := n.recorder.RecordReminderAttempt(ctx, models.ReminderAttempt{AppointmentID: r.Appointment.ID, StartsAt: r.Appointment.StartsAt, AttemptedAt: n.now(), Delivered: err == nil})
	return errors.Join(err, recordErr)
}
