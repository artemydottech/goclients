package app

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

func TestPaymentAndRefundHTTP(t *testing.T) {
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	path := "/appointments/" + itoa(id) + "/payments"
	raw := s.api.expect(http.MethodPost, path, map[string]any{"amount_minor": 40000, "method": "card"}, 201)
	var payment models.PaymentResult
	if err := json.Unmarshal(raw, &payment); err != nil {
		t.Fatal(err)
	}
	s.api.expect(http.MethodPost, "/payments/"+itoa(int(payment.ID))+"/refund", map[string]any{"amount_minor": 15000, "comment": "partial return"}, 201)
	raw = s.api.expect(http.MethodGet, path, nil, 200)
	var ledger models.PaymentLedger
	if err := json.Unmarshal(raw, &ledger); err != nil || ledger.PaidMinor != 40000 || ledger.RefundedMinor != 15000 || ledger.OutstandingMinor != 75000 {
		t.Fatalf("ledger: %s %v", raw, err)
	}
}
