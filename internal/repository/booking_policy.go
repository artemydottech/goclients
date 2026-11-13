package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/artemydottech/goclients/internal/models"
)

type BookingPolicyRepository struct{ db *sql.DB }

func NewBookingPolicyRepository(db *sql.DB) *BookingPolicyRepository {
	return &BookingPolicyRepository{db: db}
}

func (r *BookingPolicyRepository) Get(ctx context.Context, id int) (models.BookingPolicy, error) {
	p := models.BookingPolicy{CompanyID: id}
	err := r.db.QueryRowContext(ctx, "SELECT min_lead_minutes,max_advance_days,cancel_notice_minutes,reschedule_notice_minutes FROM booking_policies WHERE company_id=?", id).Scan(&p.MinLeadMinutes, &p.MaxAdvanceDays, &p.CancelNoticeMinutes, &p.RescheduleNoticeMinutes)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	return p, err
}

func (r *BookingPolicyRepository) Put(ctx context.Context, p models.BookingPolicy) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO booking_policies(company_id,min_lead_minutes,max_advance_days,cancel_notice_minutes,reschedule_notice_minutes) VALUES(?,?,?,?,?) ON CONFLICT(company_id) DO UPDATE SET min_lead_minutes=excluded.min_lead_minutes,max_advance_days=excluded.max_advance_days,cancel_notice_minutes=excluded.cancel_notice_minutes,reschedule_notice_minutes=excluded.reschedule_notice_minutes`, p.CompanyID, p.MinLeadMinutes, p.MaxAdvanceDays, p.CancelNoticeMinutes, p.RescheduleNoticeMinutes)
	return err
}
