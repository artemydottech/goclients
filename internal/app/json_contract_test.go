package app

import "testing"

func TestContractKeepStateAfterNullBodyInCompanyCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/companies", "null")
}

func TestContractKeepStateAfterArrayBodyInCompanyCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/companies", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInCompanyCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/companies", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInCompanyCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/companies", "{} {}")
}

func TestContractKeepStateAfterNullBodyInCompanyUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}", "null")
}

func TestContractKeepStateAfterArrayBodyInCompanyUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInCompanyUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInCompanyUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}", "{} {}")
}

func TestContractKeepStateAfterNullBodyInEmployeeCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/employees", "null")
}

func TestContractKeepStateAfterArrayBodyInEmployeeCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/employees", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInEmployeeCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/employees", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInEmployeeCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/employees", "{} {}")
}

func TestContractKeepStateAfterNullBodyInEmployeeUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}", "null")
}

func TestContractKeepStateAfterArrayBodyInEmployeeUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInEmployeeUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInEmployeeUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}", "{} {}")
}

func TestContractKeepStateAfterNullBodyInServiceCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/services", "null")
}

func TestContractKeepStateAfterArrayBodyInServiceCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/services", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInServiceCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/services", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInServiceCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/services", "{} {}")
}

func TestContractKeepStateAfterNullBodyInServiceUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/services/{service}", "null")
}

func TestContractKeepStateAfterArrayBodyInServiceUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/services/{service}", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInServiceUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/services/{service}", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInServiceUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/services/{service}", "{} {}")
}

func TestContractKeepStateAfterNullBodyInClientCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients", "null")
}

func TestContractKeepStateAfterArrayBodyInClientCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInClientCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInClientCreation(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients", "{} {}")
}

func TestContractKeepStateAfterNullBodyInClientUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}", "null")
}

func TestContractKeepStateAfterArrayBodyInClientUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInClientUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInClientUpdate(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}", "{} {}")
}

func TestContractKeepStateAfterNullBodyInBooking(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments", "null")
}

func TestContractKeepStateAfterArrayBodyInBooking(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInBooking(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInBooking(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments", "{} {}")
}

func TestContractKeepStateAfterNullBodyInAppointmentComment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/comment", "null")
}

func TestContractKeepStateAfterArrayBodyInAppointmentComment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/comment", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInAppointmentComment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/comment", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInAppointmentComment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/comment", "{} {}")
}

func TestContractKeepStateAfterNullBodyInAppointmentStatus(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/status", "null")
}

func TestContractKeepStateAfterArrayBodyInAppointmentStatus(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/status", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInAppointmentStatus(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/status", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInAppointmentStatus(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/status", "{} {}")
}

func TestContractKeepStateAfterNullBodyInReschedule(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/time", "null")
}

func TestContractKeepStateAfterArrayBodyInReschedule(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/time", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInReschedule(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/time", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInReschedule(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/appointments/{appointment}/time", "{} {}")
}

func TestContractKeepStateAfterNullBodyInScheduleReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/schedule", "null")
}

func TestContractKeepStateAfterArrayBodyInScheduleReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/schedule", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInScheduleReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/schedule", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInScheduleReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/schedule", "{} {}")
}

func TestContractKeepStateAfterNullBodyInServiceAssignment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/services", "null")
}

func TestContractKeepStateAfterArrayBodyInServiceAssignment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/services", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInServiceAssignment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/services", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInServiceAssignment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/employees/{employee}/services", "{} {}")
}

func TestContractKeepStateAfterNullBodyInTagReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}/tags", "null")
}

func TestContractKeepStateAfterArrayBodyInTagReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}/tags", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInTagReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}/tags", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInTagReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/clients/{client}/tags", "{} {}")
}

func TestContractKeepStateAfterNullBodyInPolicyReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}/booking-policy", "null")
}

func TestContractKeepStateAfterArrayBodyInPolicyReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}/booking-policy", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInPolicyReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}/booking-policy", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInPolicyReplacement(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "PUT", "/companies/{company}/booking-policy", "{} {}")
}

func TestContractKeepStateAfterNullBodyInPayment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments/{appointment}/payments", "null")
}

func TestContractKeepStateAfterArrayBodyInPayment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments/{appointment}/payments", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInPayment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments/{appointment}/payments", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInPayment(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/appointments/{appointment}/payments", "{} {}")
}

func TestContractKeepStateAfterNullBodyInClientMerge(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients/{client}/merge", "null")
}

func TestContractKeepStateAfterArrayBodyInClientMerge(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients/{client}/merge", "[]")
}

func TestContractKeepStateAfterTruncatedJsonInClientMerge(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients/{client}/merge", "{\"name\":")
}

func TestContractKeepStateAfterMultipleJsonValuesInClientMerge(t *testing.T) {
	t.Parallel()
	assertMalformedWrite(t, "POST", "/clients/{client}/merge", "{} {}")
}
