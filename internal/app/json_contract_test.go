package app

import "testing"

func TestContractKeepStateAfterNullBodyInCompanyCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/companies", "null")
}
