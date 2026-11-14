package app

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

func TestClientMergeHTTPValidation(t *testing.T) {
	s := newSalon(t)
	base := "/clients/" + itoa(s.clientID)
	for _, body := range []any{map[string]any{}, map[string]any{"target_id": s.clientID}, map[string]any{"target_id": -1}} {
		s.api.expect(http.MethodPost, base+"/merge", body, 400)
	}
	s.api.expect(http.MethodPost, base+"/merge-preview", map[string]any{"target_id": 99999}, 404)
}

func TestClientMergeHTTPPreservesBookingHistory(t *testing.T) {
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	target := s.api.create("/clients", map[string]any{"company_id": s.companyID, "name": "Target", "phone": "79993333333"})
	path := "/clients/" + itoa(s.clientID)
	body := map[string]any{"target_id": target, "reason": "duplicate"}
	s.api.expect(http.MethodPost, path+"/merge-preview", body, 200)
	s.api.expect(http.MethodPost, path+"/merge", body, 200)
	s.api.expect(http.MethodPost, path+"/merge", body, 200)
	s.api.expect(http.MethodGet, path, nil, 404)
	raw := s.api.expect(http.MethodGet, "/appointments/"+itoa(id), nil, 200)
	var a models.Appointment
	if err := json.Unmarshal(raw, &a); err != nil || a.ClientID != target {
		t.Fatalf("appointment: %s %v", raw, err)
	}
	raw = s.api.expect(http.MethodGet, "/clients/"+itoa(target)+"/merges", nil, 200)
	var events []models.ClientMergeEvent
	if err := json.Unmarshal(raw, &events); err != nil || len(events) != 1 {
		t.Fatalf("history: %s %v", raw, err)
	}
}
