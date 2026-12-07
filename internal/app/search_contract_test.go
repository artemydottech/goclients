package app

import "testing"

func TestContractRejectShortPhoneFilterForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&phone=123456789")
}
