package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func (r *AppointmentRepository) AddPaymentEntry(ctx context.Context, id int, request models.PaymentRequest) (models.PaymentResult, error) {
	if err := request.Validate(); err != nil {
		return models.PaymentResult{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.PaymentResult{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE appointments SET status=status WHERE id=?", id); err != nil {
		return models.PaymentResult{}, err
	}
	previous, err := scanPayment(tx.QueryRowContext(ctx, "SELECT "+paymentColumns+" FROM payments p WHERE p.appointment_id=? AND p.request_key=?", id, request.Key))
	if err == nil {
		if previous.Kind != request.Kind || previous.AmountMinor != request.AmountMinor || previous.Method != request.Method || previous.Comment != request.Comment || previous.RefundOf != request.RefundOf {
			return models.PaymentResult{}, models.ErrConflict
		}
		return models.PaymentResult{PaymentEntry: previous, Replayed: true}, nil
	}
	if err != errNoRows && err != sql.ErrNoRows {
		if !isPaymentMissing(err) {
			return models.PaymentResult{}, err
		}
	}
	a, err := appointmentIn(ctx, tx, id)
	if err != nil {
		return models.PaymentResult{}, err
	}
	total, err := models.PriceMinor(a.Price)
	if err != nil {
		return models.PaymentResult{}, err
	}
	paid, refunded, _, err := paymentTotals(ctx, tx, id)
	if err != nil {
		return models.PaymentResult{}, err
	}
	switch request.Kind {
	case "payment":
		if a.Status == models.AppointmentCancelled || a.Status == models.AppointmentNoShow {
			return models.PaymentResult{}, models.Invalid("cancelled and no-show appointments cannot receive payments")
		}
		if request.AmountMinor > total-paid+refunded || request.AmountMinor > models.MaxMoneyMinor-paid {
			return models.PaymentResult{}, models.Invalid("payment exceeds outstanding balance")
		}
	case "refund":
		parent, err := paymentIn(ctx, tx, request.RefundOf)
		if err != nil {
			return models.PaymentResult{}, err
		}
		if parent.AppointmentID != id || parent.Kind != "payment" || parent.Method != request.Method || request.AmountMinor > parent.RefundableMinor {
			return models.PaymentResult{}, models.Invalid("refund exceeds the original payment balance")
		}
	default:
		return models.PaymentResult{}, models.Invalid("invalid payment entry kind")
	}
	var parent any
	if request.RefundOf > 0 {
		parent = request.RefundOf
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO payments(appointment_id,kind,amount_minor,method,comment,refund_of,request_key,created_at) VALUES(?,?,?,?,?,?,?,?)", id, request.Kind, request.AmountMinor, request.Method, request.Comment, parent, request.Key, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return models.PaymentResult{}, err
	}
	entryID, err := res.LastInsertId()
	if err != nil {
		return models.PaymentResult{}, err
	}
	entry, err := paymentIn(ctx, tx, entryID)
	if err != nil {
		return models.PaymentResult{}, err
	}
	return models.PaymentResult{PaymentEntry: entry}, tx.Commit()
}

func isPaymentMissing(err error) bool { return errors.Is(err, models.ErrNotFound) }
