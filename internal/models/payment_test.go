package models

import (
	"strings"
	"testing"
)

func TestPaymentRequestValidation(t *testing.T) {
	for _, p := range []PaymentRequest{{AmountMinor: 0, Method: "cash"}, {AmountMinor: -1, Method: "card"}, {AmountMinor: MaxMoneyMinor + 1, Method: "card"}, {AmountMinor: 1, Method: "other"}, {AmountMinor: 1, Method: "cash", Comment: strings.Repeat("я", 501)}, {AmountMinor: 1, Method: "cash", Key: "has space"}} {
		if p.Validate() == nil {
			t.Fatalf("accepted %+v", p)
		}
	}
	for _, method := range []string{"cash", "card", "transfer"} {
		if err := (PaymentRequest{AmountMinor: 1, Method: method}).Validate(); err != nil {
			t.Fatal(err)
		}
	}
}
