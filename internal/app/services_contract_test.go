package app

import "testing"

func TestContractPreserveServicesAfterBlankNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"name": " "})
}

func TestContractPreserveServicesAfterBlankNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"name": " "})
}

func TestContractPreserveServicesAfterOversizedEmojiNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveServicesAfterOversizedEmojiNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveServicesAfterOversizedDescriptionCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"description": contractText("я", 501)})
}

func TestContractPreserveServicesAfterOversizedDescriptionUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"description": contractText("я", 501)})
}

func TestContractPreserveServicesAfterZeroDurationCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"duration": 0})
}

func TestContractPreserveServicesAfterZeroDurationUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"duration": 0})
}

func TestContractPreserveServicesAfterNegativeDurationCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"duration": -1})
}

func TestContractPreserveServicesAfterNegativeDurationUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"duration": -1})
}

func TestContractPreserveServicesAfterDurationAboveOneDayCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"duration": 1441})
}

func TestContractPreserveServicesAfterDurationAboveOneDayUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"duration": 1441})
}

func TestContractPreserveServicesAfterFractionalDurationCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"duration": 1.5})
}

func TestContractPreserveServicesAfterFractionalDurationUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"duration": 1.5})
}

func TestContractPreserveServicesAfterStringDurationCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"duration": "60"})
}

func TestContractPreserveServicesAfterStringDurationUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"duration": "60"})
}

func TestContractPreserveServicesAfterNegativePriceCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"price": -0.01})
}

func TestContractPreserveServicesAfterNegativePriceUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"price": -0.01})
}

func TestContractPreserveServicesAfterStringPriceCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "POST", map[string]any{"price": "100"})
}

func TestContractPreserveServicesAfterStringPriceUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "services", "PUT", map[string]any{"price": "100"})
}

func TestContractRoundTripServicesNameAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "services", "name", contractText("😀", 200), contractText("😀", 200))
}

func TestContractRoundTripServicesDescriptionAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "services", "description", contractText("я", 500), contractText("я", 500))
}

func TestContractRoundTripServicesDurationAt1(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "services", "duration", 1, 1)
}

func TestContractRoundTripServicesDurationAt1440(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "services", "duration", 1440, 1440)
}

func TestContractRoundTripServicesPriceAt0(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "services", "price", 0, 0)
}
