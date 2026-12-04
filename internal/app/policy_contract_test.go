package app

import "testing"

func TestContractKeepBookingPolicyAfterNegativeMinLeadMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"min_lead_minutes": -1})
}
