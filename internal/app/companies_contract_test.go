package app

import "testing"

func TestContractPreserveCompaniesAfterEmptyNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"name": ""})
}

func TestContractPreserveCompaniesAfterEmptyNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"name": ""})
}
