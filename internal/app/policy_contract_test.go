package app

import "testing"

func TestContractKeepBookingPolicyAfterNegativeMinLeadMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"min_lead_minutes": -1})
}

func TestContractKeepBookingPolicyAfterExcessiveMinLeadMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"min_lead_minutes": 43201})
}

func TestContractKeepBookingPolicyAfterNullMinLeadMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"min_lead_minutes": nil})
}

func TestContractKeepBookingPolicyAfterFractionalMinLeadMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"min_lead_minutes": 1.5})
}

func TestContractKeepBookingPolicyAfterNegativeMaxAdvanceDays(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"max_advance_days": -1})
}

func TestContractKeepBookingPolicyAfterExcessiveMaxAdvanceDays(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"max_advance_days": 731})
}

func TestContractKeepBookingPolicyAfterNullMaxAdvanceDays(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"max_advance_days": nil})
}

func TestContractKeepBookingPolicyAfterFractionalMaxAdvanceDays(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"max_advance_days": 1.5})
}

func TestContractKeepBookingPolicyAfterNegativeCancelNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"cancel_notice_minutes": -1})
}

func TestContractKeepBookingPolicyAfterExcessiveCancelNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"cancel_notice_minutes": 43201})
}

func TestContractKeepBookingPolicyAfterNullCancelNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"cancel_notice_minutes": nil})
}

func TestContractKeepBookingPolicyAfterFractionalCancelNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"cancel_notice_minutes": 1.5})
}

func TestContractKeepBookingPolicyAfterNegativeRescheduleNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"reschedule_notice_minutes": -1})
}

func TestContractKeepBookingPolicyAfterExcessiveRescheduleNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"reschedule_notice_minutes": 43201})
}

func TestContractKeepBookingPolicyAfterNullRescheduleNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"reschedule_notice_minutes": nil})
}

func TestContractKeepBookingPolicyAfterFractionalRescheduleNoticeMinutes(t *testing.T) {
	t.Parallel()
	assertPolicyRejected(t, map[string]any{"reschedule_notice_minutes": 1.5})
}
