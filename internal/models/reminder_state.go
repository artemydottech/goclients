package models

import "time"

type ReminderAttempt struct {
	ID            int64     `json:"id"`
	AppointmentID int       `json:"appointment_id"`
	StartsAt      time.Time `json:"starts_at"`
	AttemptedAt   time.Time `json:"attempted_at"`
	Delivered     bool      `json:"delivered"`
}

type ReminderState struct {
	AppointmentID int               `json:"appointment_id"`
	StartsAt      time.Time         `json:"starts_at"`
	Status        AppointmentStatus `json:"status"`
	RemindedAt    *time.Time        `json:"reminded_at"`
	LastAttemptAt *time.Time        `json:"last_attempt_at"`
	Delivered     int               `json:"delivered"`
	Failed        int               `json:"failed"`
	CanRetry      bool              `json:"can_retry"`
}
