package app

import "testing"

func TestContractPreserveServicesAfterBlankNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"name": " "})
}
