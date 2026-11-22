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

func TestContractPreserveCompaniesAfterUnicodeWhitespaceNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"name": " \t"})
}

func TestContractPreserveCompaniesAfterUnicodeWhitespaceNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"name": " \t"})
}

func TestContractPreserveCompaniesAfterOversizedCyrillicNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"name": contractText("я", 201)})
}

func TestContractPreserveCompaniesAfterOversizedCyrillicNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"name": contractText("я", 201)})
}

func TestContractPreserveCompaniesAfterOversizedEmojiNameCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveCompaniesAfterOversizedEmojiNameUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"name": contractText("😀", 201)})
}

func TestContractPreserveCompaniesAfterOversizedAddressCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"address": contractText("я", 501)})
}

func TestContractPreserveCompaniesAfterOversizedAddressUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"address": contractText("я", 501)})
}

func TestContractPreserveCompaniesAfterOversizedGeolocationCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"geolocation": contractText("я", 501)})
}

func TestContractPreserveCompaniesAfterOversizedGeolocationUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"geolocation": contractText("я", 501)})
}

func TestContractPreserveCompaniesAfterOversizedScheduleCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"schedule": contractText("я", 1001)})
}

func TestContractPreserveCompaniesAfterOversizedScheduleUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"schedule": contractText("я", 1001)})
}

func TestContractPreserveCompaniesAfterRelativeWebsiteCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"site": "/relative"})
}

func TestContractPreserveCompaniesAfterRelativeWebsiteUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"site": "/relative"})
}

func TestContractPreserveCompaniesAfterFtpWebsiteCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"site": "ftp://example.com"})
}

func TestContractPreserveCompaniesAfterFtpWebsiteUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"site": "ftp://example.com"})
}

func TestContractPreserveCompaniesAfterDataLogoCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"logo": "data:image/png;base64,abc"})
}

func TestContractPreserveCompaniesAfterDataLogoUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"logo": "data:image/png;base64,abc"})
}

func TestContractPreserveCompaniesAfterProtocolRelativeLogoCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"logo": "//example.com/a.png"})
}

func TestContractPreserveCompaniesAfterProtocolRelativeLogoUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"logo": "//example.com/a.png"})
}

func TestContractPreserveCompaniesAfterUnknownTimezoneCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"timezone": "Mars/Olympus"})
}

func TestContractPreserveCompaniesAfterUnknownTimezoneUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"timezone": "Mars/Olympus"})
}

func TestContractPreserveCompaniesAfterUnknownSocialNetworkCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"socials": map[string]any{"unsupported": "contact"}})
}

func TestContractPreserveCompaniesAfterUnknownSocialNetworkUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"socials": map[string]any{"unsupported": "contact"}})
}

func TestContractPreserveCompaniesAfterOversizedSocialContactCreation(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "POST", map[string]any{"socials": map[string]any{"telegram": contractText("я", 501)}})
}

func TestContractPreserveCompaniesAfterOversizedSocialContactUpdate(t *testing.T) {
	t.Parallel()
	assertCatalogRejected(t, "companies", "PUT", map[string]any{"socials": map[string]any{"telegram": contractText("я", 501)}})
}

func TestContractRoundTripCompaniesNameAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "companies", "name", contractText("😀", 200), contractText("😀", 200))
}

func TestContractRoundTripCompaniesAddressAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "companies", "address", contractText("я", 500), contractText("я", 500))
}

func TestContractRoundTripCompaniesGeolocationAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "companies", "geolocation", contractText("я", 500), contractText("я", 500))
}

func TestContractRoundTripCompaniesScheduleAtUnicodeLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "companies", "schedule", contractText("я", 1000), contractText("я", 1000))
}

func TestContractRoundTripCompaniesTimezoneAtAsiaYekaterinburg(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "companies", "timezone", "Asia/Yekaterinburg", "Asia/Yekaterinburg")
}

func TestContractRoundTripCompaniesSiteAtHttpsExampleComPathQ1(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "companies", "site", "https://example.com/path?q=1", "https://example.com/path?q=1")
}

func TestContractRoundTripCompaniesSocialsAtSocialContactLimit(t *testing.T) {
	t.Parallel()
	assertCatalogRoundTrip(t, "companies", "socials", map[string]any{"telegram": contractText("я", 500)}, map[string]any{"telegram": contractText("я", 500)})
}
