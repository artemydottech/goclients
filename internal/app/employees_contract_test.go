package app

import "testing"

func TestContractPreserveEmployeesAfterBlankNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"name": "\t\n"})
}
