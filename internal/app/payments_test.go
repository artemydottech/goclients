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

func TestPaymentHTTPRejectsInvalidMoneyAndMissingParents(t *testing.T) {
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	path := "/appointments/" + itoa(id) + "/payments"
	for _, body := range []any{map[string]any{}, map[string]any{"amount_minor": 1.5, "method": "cash"}, map[string]any{"amount_minor": -1, "method": "cash"}, map[string]any{"amount_minor": 100001, "method": "cash"}, map[string]any{"amount_minor": 100, "method": "bitcoin"}} {
		s.api.expect(http.MethodPost, path, body, 400)
	}
	s.api.expect(http.MethodGet, "/appointments/999999/payments", nil, 404)
	s.api.expect(http.MethodPost, "/payments/999999/refund", map[string]any{"amount_minor": 100}, 404)
}

func TestPaymentReceiptInspectionAndRefundParentValidation(t *testing.T) {
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	raw := s.api.expect(http.MethodPost, "/appointments/"+itoa(id)+"/payments", map[string]any{"amount_minor": 10000, "method": "cash"}, 201)
	receipt := decodeID(t, raw)
	s.api.expect(http.MethodGet, "/payments/"+itoa(receipt), nil, 200)
	raw = s.api.expect(http.MethodPost, "/payments/"+itoa(receipt)+"/refund", map[string]any{"amount_minor": 1000}, 201)
	refund := decodeID(t, raw)
	s.api.expect(http.MethodPost, "/payments/"+itoa(refund)+"/refund", map[string]any{"amount_minor": 100}, 400)
	s.api.expect(http.MethodGet, "/payments/0", nil, 400)
}
