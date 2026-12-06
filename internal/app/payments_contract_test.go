package app

import "testing"

func TestContractKeepLedgerAfterZeroPayment(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"amount_minor": 0})
}

func TestContractKeepLedgerAfterNegativePayment(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"amount_minor": -1})
}

func TestContractKeepLedgerAfterFractionalMinorUnits(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"amount_minor": 1.5})
}
