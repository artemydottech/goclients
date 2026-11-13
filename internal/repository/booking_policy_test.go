package repository

import (
	"context"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

func TestBookingPolicyRoundTripAndIsolation(t *testing.T) {
	f := newReminderFixture(t)
	ctx := context.Background()
	r := NewBookingPolicyRepository(f.db)
	p, err := r.Get(ctx, f.companyID)
	if err != nil || p.MinLeadMinutes != 0 {
		t.Fatalf("defaults: %+v %v", p, err)
	}
	want := models.BookingPolicy{CompanyID: f.companyID, MinLeadMinutes: 60, MaxAdvanceDays: 90, CancelNoticeMinutes: 120, RescheduleNoticeMinutes: 180}
	if err := r.Put(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, f.companyID)
	if err != nil || got != want {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	other, err := r.Get(ctx, 99999)
	if err != nil || other.MinLeadMinutes != 0 {
		t.Fatalf("isolation: %+v %v", other, err)
	}
}

func TestBookingPolicyCancellationAndCascade(t *testing.T) {
	f := newReminderFixture(t)
	r := NewBookingPolicyRepository(f.db)
	ctx := context.Background()
	if err := r.Put(ctx, models.BookingPolicy{CompanyID: f.companyID, MinLeadMinutes: 10}); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := r.Get(cancelled, f.companyID); err == nil {
		t.Fatal("cancel ignored")
	}
	if err := NewCompanyRepository(f.db).DeleteCompanyById(ctx, f.companyID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := f.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM booking_policies").Scan(&n); err != nil || n != 0 {
		t.Fatalf("cascade: %d %v", n, err)
	}
}
