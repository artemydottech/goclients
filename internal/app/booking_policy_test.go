package app

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

func policyBody(lead, horizon, cancel, move int) map[string]any {
	return map[string]any{"min_lead_minutes": lead, "max_advance_days": horizon, "cancel_notice_minutes": cancel, "reschedule_notice_minutes": move}
}

func TestBookingPolicyHTTPValidation(t *testing.T) {
	s := newSalon(t)
	path := "/companies/" + itoa(s.companyID) + "/booking-policy"
	s.api.expect(http.MethodPut, path, policyBody(30, 60, 120, 120), 204)
	raw := s.api.expect(http.MethodGet, path, nil, 200)
	var p models.BookingPolicy
	if err := json.Unmarshal(raw, &p); err != nil || p.MinLeadMinutes != 30 {
		t.Fatalf("policy: %s %v", raw, err)
	}
	for _, body := range []any{map[string]any{}, policyBody(-1, 0, 0, 0), policyBody(0, 731, 0, 0), map[string]any{"min_lead_minutes": nil}} {
		s.api.expect(http.MethodPut, path, body, 400)
	}
	s.api.expect(http.MethodGet, "/companies/99999/booking-policy", nil, 404)
}

func TestBookingPolicyLimitsSlotsAndAppointments(t *testing.T) {
	s := newSalon(t)
	path := "/companies/" + itoa(s.companyID) + "/booking-policy"
	s.api.expect(http.MethodPut, path, policyBody(0, 2, 0, 0), 204)
	if code, _ := s.book(s.at(10, 0)); code != 400 {
		t.Fatal(code)
	}
	if slots := s.slots(); len(slots) != 0 {
		t.Fatal(slots)
	}
	s.api.expect(http.MethodPut, path, policyBody(0, 0, 0, 0), 204)
	s.mustBook(s.at(10, 0))
}

func TestPolicyBlocksLateActionsWithoutChangingAppointment(t *testing.T) {
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	path := "/companies/" + itoa(s.companyID) + "/booking-policy"
	s.api.expect(http.MethodPut, path, policyBody(0, 0, 43200, 43200), 204)
	s.api.expect(http.MethodPut, "/appointments/"+itoa(id)+"/status", map[string]any{"status": "cancelled"}, 400)
	s.api.expect(http.MethodPut, "/appointments/"+itoa(id)+"/time", map[string]any{"starts_at": s.at(11, 0)}, 400)
	raw := s.api.expect(http.MethodGet, "/appointments/"+itoa(id), nil, 200)
	var got models.Appointment
	if err := json.Unmarshal(raw, &got); err != nil || got.Status != models.AppointmentPending || !got.StartsAt.Equal(s.at(10, 0)) {
		t.Fatalf("changed: %s %v", raw, err)
	}
}

func TestPolicyUpdatesDoNotBreakIdempotentBookingReplay(t *testing.T) {
	s := newSalon(t)
	_, id, _ := keyedBooking(t, s, "policy-retry", "")
	s.api.expect(http.MethodPut, "/companies/"+itoa(s.companyID)+"/booking-policy", policyBody(0, 1, 0, 0), 204)
	code, retry, replay := keyedBooking(t, s, "policy-retry", "")
	if code != 201 || retry != id || replay != "true" {
		t.Fatalf("replay: %d %d %q", code, retry, replay)
	}
}
