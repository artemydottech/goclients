package app

import "testing"

func TestContractRejectExcessiveLimitForCompanies(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/companies?limit=201")
}
