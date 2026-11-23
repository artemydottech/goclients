package app

import "testing"

func TestContractPreserveClientsAfterBlankNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"name": " "})
}

func TestContractPreserveClientsAfterBlankNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"name": " "})
}

func TestContractPreserveClientsAfterOversizedEmojiNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveClientsAfterOversizedEmojiNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveClientsAfterShortPhoneCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"phone": "123456789"})
}

func TestContractPreserveClientsAfterShortPhoneUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"phone": "123456789"})
}

func TestContractPreserveClientsAfterLongPhoneCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"phone": "1234567890123456"})
}

func TestContractPreserveClientsAfterLongPhoneUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"phone": "1234567890123456"})
}

func TestContractPreserveClientsAfterFullwidthPhoneCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"phone": "１２３４５６７８９０"})
}

func TestContractPreserveClientsAfterFullwidthPhoneUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"phone": "１２３４５６７８９０"})
}

func TestContractPreserveClientsAfterArabicIndicPhoneCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"phone": "١٢٣٤٥٦٧٨٩٠"})
}

func TestContractPreserveClientsAfterArabicIndicPhoneUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"phone": "١٢٣٤٥٦٧٨٩٠"})
}

func TestContractPreserveClientsAfterDisplayNameEmailCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"email": "Anna <anna@example.com>"})
}

func TestContractPreserveClientsAfterDisplayNameEmailUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"email": "Anna <anna@example.com>"})
}

func TestContractPreserveClientsAfterIncompleteEmailCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"email": "anna@"})
}

func TestContractPreserveClientsAfterIncompleteEmailUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"email": "anna@"})
}

func TestContractPreserveClientsAfterMultipleEmailAddressesCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"email": "a@example.com,b@example.com"})
}

func TestContractPreserveClientsAfterMultipleEmailAddressesUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"email": "a@example.com,b@example.com"})
}

func TestContractPreserveClientsAfterOversizedEmojiCommentCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "POST", map[string]any{"comment": contractText("😀", 1001)})
}

func TestContractPreserveClientsAfterOversizedEmojiCommentUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "clients", "PUT", map[string]any{"comment": contractText("😀", 1001)})
}

func TestContractRoundTripClientsNameAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "clients", "name", contractText("😀", 200), contractText("😀", 200))
}

func TestContractRoundTripClientsPhoneAt1234567890(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "clients", "phone", "1234567890", "1234567890")
}

func TestContractRoundTripClientsPhoneAt123456789012345(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "clients", "phone", "123456789012345", "123456789012345")
}

func TestContractRoundTripClientsCommentAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "clients", "comment", contractText("😀", 1000), contractText("😀", 1000))
}

func TestContractRoundTripClientsEmailAtAnnaBookingExampleCom(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "clients", "email", "anna+booking@example.com", "anna+booking@example.com")
}
