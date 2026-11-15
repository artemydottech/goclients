package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

const paymentColumns = `p.id,p.appointment_id,p.kind,p.amount_minor,p.method,p.comment,COALESCE(p.refund_of,0),CASE WHEN p.kind='payment' THEN p.amount_minor-COALESCE((SELECT SUM(r.amount_minor) FROM payments r WHERE r.refund_of=p.id),0) ELSE 0 END,p.created_at`

func scanPayment(row rowScanner) (models.PaymentEntry, error) {
	var p models.PaymentEntry
	var at string
	err := row.Scan(&p.ID, &p.AppointmentID, &p.Kind, &p.AmountMinor, &p.Method, &p.Comment, &p.RefundOf, &p.RefundableMinor, &at)
	if err != nil {
		return p, mapNoRows(err)
	}
	p.CreatedAt, err = time.Parse(time.RFC3339Nano, at)
	return p, err
}

func paymentIn(ctx context.Context, q querier, id int64) (models.PaymentEntry, error) {
	return scanPayment(q.QueryRowContext(ctx, "SELECT "+paymentColumns+" FROM payments p WHERE p.id=?", id))
}

func (r *AppointmentRepository) GetPayment(ctx context.Context, id int64) (models.PaymentEntry, error) {
	return paymentIn(ctx, r.db, id)
}

func paymentTotals(ctx context.Context, q querier, id int) (int64, int64, int, error) {
	var paid, refunded int64
	var count int
	err := q.QueryRowContext(ctx, "SELECT COALESCE(SUM(CASE WHEN kind='payment' THEN amount_minor ELSE 0 END),0),COALESCE(SUM(CASE WHEN kind='refund' THEN amount_minor ELSE 0 END),0),COUNT(*) FROM payments WHERE appointment_id=?", id).Scan(&paid, &refunded, &count)
	return paid, refunded, count, err
}

func (r *AppointmentRepository) GetPaymentLedger(ctx context.Context, id int, page models.Page) (models.PaymentLedger, error) {
	result := models.PaymentLedger{AppointmentID: id, Currency: "RUB", Entries: []models.PaymentEntry{}}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	a, err := appointmentIn(ctx, tx, id)
	if err != nil {
		return result, err
	}
	result.TotalMinor, err = models.PriceMinor(a.Price)
	if err != nil {
		return result, err
	}
	result.PaidMinor, result.RefundedMinor, result.EntryCount, err = paymentTotals(ctx, tx, id)
	if err != nil {
		return result, err
	}
	result.OutstandingMinor = result.TotalMinor - result.PaidMinor + result.RefundedMinor
	query, args := paginate("SELECT "+paymentColumns+" FROM payments p WHERE p.appointment_id=? ORDER BY p.id DESC", []any{id}, page)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			rows.Close()
			return result, err
		}
		result.Entries = append(result.Entries, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}
