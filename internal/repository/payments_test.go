package repository

import (
	"context"
	"testing"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func paymentFixture(t *testing.T) (reminderFixture, int) {
	t.Helper()
	f := newReminderFixture(t)
	id := f.book(t, time.Now().Add(time.Hour), models.AppointmentPending)
	if _, err := f.db.Exec("UPDATE appointments SET price=1000 WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	return f, id
}

func payRequest(key string, amount int64) models.PaymentRequest {
	return models.PaymentRequest{Kind: "payment", AmountMinor: amount, Method: "card", Key: key}
}

func TestPartialPaymentsAndOutstandingBalance(t *testing.T) {
	f, id := paymentFixture(t)
	ctx := context.Background()
	if _, err := f.repo.AddPaymentEntry(ctx, id, payRequest("one", 30000)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.AddPaymentEntry(ctx, id, payRequest("two", 20000)); err != nil {
		t.Fatal(err)
	}
	ledger, err := f.repo.GetPaymentLedger(ctx, id, models.Page{})
	if err != nil || ledger.PaidMinor != 50000 || ledger.OutstandingMinor != 50000 || len(ledger.Entries) != 2 {
		t.Fatalf("ledger: %+v %v", ledger, err)
	}
	if _, err := f.repo.AddPaymentEntry(ctx, id, payRequest("too-much", 50001)); err == nil {
		t.Fatal("overpayment accepted")
	}
}

func TestRefundsCannotExceedTheOriginalPayment(t *testing.T) {
	f, id := paymentFixture(t)
	ctx := context.Background()
	paid, err := f.repo.AddPaymentEntry(ctx, id, payRequest("paid", 40000))
	if err != nil {
		t.Fatal(err)
	}
	refund := models.PaymentRequest{Kind: "refund", AmountMinor: 25000, Method: "card", RefundOf: paid.ID, Key: "refund"}
	if _, err := f.repo.AddPaymentEntry(ctx, id, refund); err != nil {
		t.Fatal(err)
	}
	refund.Key = "extra"
	refund.AmountMinor = 15001
	if _, err := f.repo.AddPaymentEntry(ctx, id, refund); err == nil {
		t.Fatal("over-refund accepted")
	}
	ledger, err := f.repo.GetPaymentLedger(ctx, id, models.Page{})
	if err != nil || ledger.RefundedMinor != 25000 || ledger.OutstandingMinor != 85000 {
		t.Fatalf("refund ledger: %+v %v", ledger, err)
	}
}
