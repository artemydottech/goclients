package app

import "testing"

func TestContractRejectExcessiveLimitForCompanies(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/companies?limit=201")
}

func TestContractRejectFractionalLimitForCompanies(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/companies?limit=1.5")
}

func TestContractRejectNegativeOffsetForCompanies(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/companies?offset=-1")
}

func TestContractRejectOverflowOffsetForCompanies(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/companies?offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForEmployees(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/employees?limit=-1")
}

func TestContractRejectExcessiveLimitForEmployees(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/employees?limit=201")
}

func TestContractRejectFractionalLimitForEmployees(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/employees?limit=1.5")
}

func TestContractRejectNegativeOffsetForEmployees(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/employees?offset=-1")
}

func TestContractRejectOverflowOffsetForEmployees(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/employees?offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForServices(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/services?limit=-1")
}

func TestContractRejectExcessiveLimitForServices(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/services?limit=201")
}

func TestContractRejectFractionalLimitForServices(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/services?limit=1.5")
}

func TestContractRejectNegativeOffsetForServices(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/services?offset=-1")
}

func TestContractRejectOverflowOffsetForServices(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/services?offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForClients(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients?limit=-1")
}

func TestContractRejectExcessiveLimitForClients(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients?limit=201")
}

func TestContractRejectFractionalLimitForClients(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients?limit=1.5")
}

func TestContractRejectNegativeOffsetForClients(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients?offset=-1")
}

func TestContractRejectOverflowOffsetForClients(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients?offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForAppointments(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments?limit=-1")
}

func TestContractRejectExcessiveLimitForAppointments(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments?limit=201")
}

func TestContractRejectFractionalLimitForAppointments(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments?limit=1.5")
}

func TestContractRejectNegativeOffsetForAppointments(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments?offset=-1")
}

func TestContractRejectOverflowOffsetForAppointments(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments?offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&limit=-1")
}

func TestContractRejectExcessiveLimitForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&limit=201")
}

func TestContractRejectFractionalLimitForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&limit=1.5")
}

func TestContractRejectNegativeOffsetForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&offset=-1")
}

func TestContractRejectOverflowOffsetForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&limit=-1")
}

func TestContractRejectExcessiveLimitForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&limit=201")
}

func TestContractRejectFractionalLimitForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&limit=1.5")
}

func TestContractRejectNegativeOffsetForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&offset=-1")
}

func TestContractRejectOverflowOffsetForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&limit=-1")
}

func TestContractRejectExcessiveLimitForAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&limit=201")
}

func TestContractRejectFractionalLimitForAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&limit=1.5")
}

func TestContractRejectNegativeOffsetForAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&offset=-1")
}

func TestContractRejectOverflowOffsetForAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForAppointmentExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/export?company_id=1&limit=-1")
}

func TestContractRejectExcessiveLimitForAppointmentExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/export?company_id=1&limit=201")
}

func TestContractRejectFractionalLimitForAppointmentExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/export?company_id=1&limit=1.5")
}

func TestContractRejectNegativeOffsetForAppointmentExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/export?company_id=1&offset=-1")
}

func TestContractRejectOverflowOffsetForAppointmentExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/export?company_id=1&offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForPaymentLedger(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/payments?limit=-1")
}

func TestContractRejectExcessiveLimitForPaymentLedger(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/payments?limit=201")
}

func TestContractRejectFractionalLimitForPaymentLedger(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/payments?limit=1.5")
}

func TestContractRejectNegativeOffsetForPaymentLedger(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/payments?offset=-1")
}

func TestContractRejectOverflowOffsetForPaymentLedger(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/payments?offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForReminderAttempts(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/reminder/attempts?limit=-1")
}

func TestContractRejectExcessiveLimitForReminderAttempts(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/reminder/attempts?limit=201")
}

func TestContractRejectFractionalLimitForReminderAttempts(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/reminder/attempts?limit=1.5")
}

func TestContractRejectNegativeOffsetForReminderAttempts(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/reminder/attempts?offset=-1")
}

func TestContractRejectOverflowOffsetForReminderAttempts(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/1/reminder/attempts?offset=999999999999999999999")
}

func TestContractRejectNegativeLimitForMergeHistory(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/1/merges?limit=-1")
}

func TestContractRejectExcessiveLimitForMergeHistory(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/1/merges?limit=201")
}

func TestContractRejectFractionalLimitForMergeHistory(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/1/merges?limit=1.5")
}

func TestContractRejectNegativeOffsetForMergeHistory(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/1/merges?offset=-1")
}

func TestContractRejectOverflowOffsetForMergeHistory(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/1/merges?offset=999999999999999999999")
}
