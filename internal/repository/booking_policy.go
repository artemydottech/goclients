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
