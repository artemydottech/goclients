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

func TestContractKeepLedgerAfterUnsafeMinorUnits(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"amount_minor": 9007199254740992})
}

func TestContractKeepLedgerAfterOverpayment(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"amount_minor": 100001})
}

func TestContractKeepLedgerAfterMissingPaymentMethod(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"method": ""})
}

func TestContractKeepLedgerAfterCaseVariantPaymentMethod(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"method": "Cash"})
}

func TestContractKeepLedgerAfterUnsupportedPaymentMethod(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"method": "crypto"})
}

func TestContractKeepLedgerAfterOversizedPaymentNote(t *testing.T) {
	t.Parallel()
	assertPaymentRejected(t, map[string]any{"comment": contractText("😀", 501)})
}
