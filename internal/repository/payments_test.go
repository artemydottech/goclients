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
