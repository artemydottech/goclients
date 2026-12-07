package app

import "testing"

func TestContractRejectShortPhoneFilterForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&phone=123456789")
}

func TestContractRejectLongPhoneFilterForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&phone=1234567890123456")
}

func TestContractRejectControlTagFilterForClientSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/search?company_id=1&tag=%00")
}

func TestContractRejectShortPhoneFilterForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&phone=123456789")
}

func TestContractRejectLongPhoneFilterForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&phone=1234567890123456")
}

func TestContractRejectControlTagFilterForClientExport(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/clients/export?company_id=1&tag=%00")
}

func TestContractRejectZeroCompanyIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=0")
}

func TestContractRejectNegativeCompanyIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=-1")
}

func TestContractRejectFractionalCompanyIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1.5")
}

func TestContractRejectZeroClientIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&client_id=0")
}

func TestContractRejectNegativeClientIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&client_id=-1")
}

func TestContractRejectFractionalClientIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&client_id=1.5")
}

func TestContractRejectZeroEmployeeIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&employee_id=0")
}

func TestContractRejectNegativeEmployeeIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&employee_id=-1")
}

func TestContractRejectFractionalEmployeeIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&employee_id=1.5")
}

func TestContractRejectZeroServiceIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&service_id=0")
}

func TestContractRejectNegativeServiceIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&service_id=-1")
}

func TestContractRejectFractionalServiceIdInAppointmentSearch(t *testing.T) {
	t.Parallel()
	assertQueryRejected(t, "/appointments/search?company_id=1&service_id=1.5")
}
