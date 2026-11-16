package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func (r *AppointmentRepository) RecordReminderAttempt(ctx context.Context, a models.ReminderAttempt) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO reminder_attempts(appointment_id,starts_at,attempted_at,delivered) VALUES(?,?,?,?)", a.AppointmentID, a.StartsAt.UTC().Format(time.RFC3339Nano), a.AttemptedAt.UTC().Format(time.RFC3339Nano), a.Delivered)
	return err
}

func (r *AppointmentRepository) GetReminderState(ctx context.Context, id int) (models.ReminderState, error) {
	var s models.ReminderState
	var start, status string
	var reminded, last sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT id,starts_at,status,NULLIF(reminded_at,''),(SELECT attempted_at FROM reminder_attempts WHERE appointment_id=a.id ORDER BY id DESC LIMIT 1),(SELECT COUNT(*) FROM reminder_attempts WHERE appointment_id=a.id AND delivered=1),(SELECT COUNT(*) FROM reminder_attempts WHERE appointment_id=a.id AND delivered=0) FROM appointments a WHERE id=?`, id).Scan(&s.AppointmentID, &start, &status, &reminded, &last, &s.Delivered, &s.Failed)
	if err != nil {
		return s, mapNoRows(err)
	}
	s.Status = models.AppointmentStatus(status)
	s.StartsAt, err = time.Parse(time.RFC3339Nano, start)
	if err != nil {
		return s, err
	}
	if reminded.Valid {
		at, err := time.Parse(time.RFC3339Nano, reminded.String)
		if err != nil {
			return s, err
		}
		s.RemindedAt = &at
	}
	if last.Valid {
		at, err := time.Parse(time.RFC3339Nano, last.String)
		if err != nil {
			return s, err
		}
		s.LastAttemptAt = &at
	}
	return s, nil
}

func (r *AppointmentRepository) GetReminderAttempts(ctx context.Context, id int, page models.Page) ([]models.ReminderAttempt, error) {
	query, args := paginate("SELECT id,appointment_id,starts_at,attempted_at,delivered FROM reminder_attempts WHERE appointment_id=? ORDER BY id DESC", []any{id}, page)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []models.ReminderAttempt{}
	for rows.Next() {
		var a models.ReminderAttempt
		var start, at string
		if err := rows.Scan(&a.ID, &a.AppointmentID, &start, &at, &a.Delivered); err != nil {
			return nil, err
		}
		a.StartsAt, err = time.Parse(time.RFC3339Nano, start)
		if err != nil {
			return nil, err
		}
		a.AttemptedAt, err = time.Parse(time.RFC3339Nano, at)
		if err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

func (r *AppointmentRepository) QueueReminder(ctx context.Context, id int, now time.Time) error {
	result, err := r.db.ExecContext(ctx, "UPDATE appointments SET reminded_at='' WHERE id=? AND starts_at>? AND status IN ('pending','confirmed')", id, now.UTC().Format(timeLayout))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if _, err := r.GetAppointmentById(ctx, id); err != nil {
			return err
		}
		return models.Invalid("only future active appointments can be queued for reminders")
	}
	return nil
}
