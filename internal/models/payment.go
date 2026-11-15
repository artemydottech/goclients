package models

import (
	"time"
	"unicode/utf8"
)

type PaymentRequest struct {
	AmountMinor int64  `json:"amount_minor"`
	Method      string `json:"method"`
	Comment     string `json:"comment"`
	Key         string `json:"-"`
	Kind        string `json:"-"`
	RefundOf    int64  `json:"-"`
}

func (p PaymentRequest) Validate() error {
	if p.AmountMinor <= 0 || p.AmountMinor > MaxMoneyMinor {
		return Invalid("amount_minor must be a positive safe integer")
	}
	if p.Method != "cash" && p.Method != "card" && p.Method != "transfer" {
		return Invalid("method must be cash, card or transfer")
	}
	if utf8.RuneCountInString(p.Comment) > 500 {
		return Invalid("payment comment cannot exceed 500 characters")
	}
	if p.Key != "" {
		return ValidateBookingKey(p.Key)
	}
	return nil
}

type PaymentEntry struct {
	ID              int64     `json:"id"`
	AppointmentID   int       `json:"appointment_id"`
	Kind            string    `json:"kind"`
	AmountMinor     int64     `json:"amount_minor"`
	Method          string    `json:"method"`
	Comment         string    `json:"comment"`
	RefundOf        int64     `json:"refund_of"`
	RefundableMinor int64     `json:"refundable_minor"`
	CreatedAt       time.Time `json:"created_at"`
}

type PaymentResult struct {
	PaymentEntry
	Replayed bool `json:"replayed"`
}

type PaymentLedger struct {
	AppointmentID    int            `json:"appointment_id"`
	Currency         string         `json:"currency"`
	TotalMinor       int64          `json:"total_minor"`
	PaidMinor        int64          `json:"paid_minor"`
	RefundedMinor    int64          `json:"refunded_minor"`
	OutstandingMinor int64          `json:"outstanding_minor"`
	EntryCount       int            `json:"entry_count"`
	Entries          []PaymentEntry `json:"entries"`
}
