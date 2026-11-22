package app

import "testing"

func TestContractPreserveEmployeesAfterBlankNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"name": "\t\n"})
}

func TestContractPreserveEmployeesAfterBlankNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"name": "\t\n"})
}

func TestContractPreserveEmployeesAfterUnicodeWhitespaceSurnameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"surname": " "})
}

func TestContractPreserveEmployeesAfterUnicodeWhitespaceSurnameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"surname": " "})
}

func TestContractPreserveEmployeesAfterOversizedEmojiNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveEmployeesAfterOversizedEmojiNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveEmployeesAfterOversizedSurnameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"surname": contractText("я", 201)})
}

func TestContractPreserveEmployeesAfterOversizedSurnameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"surname": contractText("я", 201)})
}

func TestContractPreserveEmployeesAfterOversizedPositionCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"position": contractText("я", 501)})
}

func TestContractPreserveEmployeesAfterOversizedPositionUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"position": contractText("я", 501)})
}

func TestContractPreserveEmployeesAfterOversizedAvatarCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"avatar": contractText("a", 501)})
}

func TestContractPreserveEmployeesAfterOversizedAvatarUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"avatar": contractText("a", 501)})
}

func TestContractPreserveEmployeesAfterNumericNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"name": 123})
}

func TestContractPreserveEmployeesAfterNumericNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"name": 123})
}

func TestContractPreserveEmployeesAfterArraySurnameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "POST", map[string]any{"surname": []any{}})
}

func TestContractPreserveEmployeesAfterArraySurnameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "employees", "PUT", map[string]any{"surname": []any{}})
}

func TestContractRoundTripEmployeesNameAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "employees", "name", contractText("😀", 200), contractText("😀", 200))
}

func TestContractRoundTripEmployeesSurnameAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "employees", "surname", contractText("я", 200), contractText("я", 200))
}

func TestContractRoundTripEmployeesPositionAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "employees", "position", contractText("я", 500), contractText("я", 500))
}

func TestContractRoundTripEmployeesAvatarAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "employees", "avatar", contractText("a", 500), contractText("a", 500))
}
