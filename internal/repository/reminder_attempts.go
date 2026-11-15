package repository

import (
	"context"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func (r *AppointmentRepository) RecordReminderAttempt(ctx context.Context, a models.ReminderAttempt) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO reminder_attempts(appointment_id,starts_at,attempted_at,delivered) VALUES(?,?,?,?)", a.AppointmentID, a.StartsAt.UTC().Format(time.RFC3339Nano), a.AttemptedAt.UTC().Format(time.RFC3339Nano), a.Delivered)
	return err
}
