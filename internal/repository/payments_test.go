package repository

import (
	"context"
	"errors"
	"sync"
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

func TestPaymentKeysReplayAndRejectChangedPayloads(t *testing.T) {
	f, id := paymentFixture(t)
	ctx := context.Background()
	request := payRequest("same", 10000)
	first, err := f.repo.AddPaymentEntry(ctx, id, request)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := f.repo.AddPaymentEntry(ctx, id, request)
	if err != nil || retry.ID != first.ID || !retry.Replayed {
		t.Fatalf("replay: %+v %v", retry, err)
	}
	request.AmountMinor++
	if _, err := f.repo.AddPaymentEntry(ctx, id, request); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("key conflict: %v", err)
	}
}

func TestConcurrentPaymentsCannotOverdrawOutstandingBalance(t *testing.T) {
	f, id := paymentFixture(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	success := make(chan bool, 2)
	for _, key := range []string{"a", "b"} {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			_, err := f.repo.AddPaymentEntry(ctx, id, payRequest(key, 70000))
			success <- err == nil
		}(key)
	}
	wg.Wait()
	close(success)
	count := 0
	for ok := range success {
		if ok {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("successful payments: %d", count)
	}
	ledger, err := f.repo.GetPaymentLedger(ctx, id, models.Page{})
	if err != nil || ledger.PaidMinor != 70000 {
		t.Fatalf("ledger: %+v %v", ledger, err)
	}
}

func TestPaymentFailureAndCancelledContextLeaveNoReceipt(t *testing.T) {
	f, id := paymentFixture(t)
	ctx := context.Background()
	if _, err := f.db.Exec(`CREATE TRIGGER reject_payment BEFORE INSERT ON payments BEGIN SELECT RAISE(ABORT,'payment storage unavailable'); END;`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.AddPaymentEntry(ctx, id, payRequest("failure", 10000)); err == nil {
		t.Fatal("expected failure")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := f.repo.GetPaymentLedger(cancelled, id, models.Page{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ledger, err := f.repo.GetPaymentLedger(ctx, id, models.Page{})
	if err != nil || ledger.EntryCount != 0 {
		t.Fatalf("partial receipt: %+v %v", ledger, err)
	}
}

func TestCancelledBookingsAllowRefundsButRejectNewPayments(t *testing.T) {
	f, id := paymentFixture(t)
	ctx := context.Background()
	payment, err := f.repo.AddPaymentEntry(ctx, id, payRequest("pay", 10000))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repo.UpdateStatus(ctx, id, models.AppointmentCancelled); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.AddPaymentEntry(ctx, id, payRequest("new", 1000)); err == nil {
		t.Fatal("cancelled payment accepted")
	}
	if _, err := f.repo.AddPaymentEntry(ctx, id, models.PaymentRequest{Kind: "refund", AmountMinor: 10000, Method: "card", RefundOf: payment.ID, Key: "return"}); err != nil {
		t.Fatal(err)
	}
	ledger, err := f.repo.GetPaymentLedger(ctx, id, models.Page{Limit: 1})
	if err != nil || ledger.EntryCount != 2 || len(ledger.Entries) != 1 || ledger.OutstandingMinor != 100000 {
		t.Fatalf("paged balance: %+v %v", ledger, err)
	}
}

func TestRefundRetriesDoNotConsumeRemainingRefundBalance(t *testing.T) {
	f, id := paymentFixture(t)
	ctx := context.Background()
	payment, err := f.repo.AddPaymentEntry(ctx, id, payRequest("paid", 40000))
	if err != nil {
		t.Fatal(err)
	}
	request := models.PaymentRequest{Kind: "refund", AmountMinor: 40000, Method: "card", RefundOf: payment.ID, Key: "full-refund"}
	first, err := f.repo.AddPaymentEntry(ctx, id, request)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := f.repo.AddPaymentEntry(ctx, id, request)
	if err != nil || retry.ID != first.ID || !retry.Replayed {
		t.Fatalf("refund replay: %+v %v", retry, err)
	}
	ledger, err := f.repo.GetPaymentLedger(ctx, id, models.Page{})
	if err != nil || ledger.EntryCount != 2 || ledger.RefundedMinor != 40000 {
		t.Fatalf("duplicate refund: %+v %v", ledger, err)
	}
}
