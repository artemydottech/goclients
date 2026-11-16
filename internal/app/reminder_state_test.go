package app

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

func TestReminderStateAndRetryHTTP(t *testing.T) {
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	path := "/appointments/" + itoa(id) + "/reminder"
	raw := s.api.expect(http.MethodGet, path, nil, 200)
	var state models.ReminderState
	if err := json.Unmarshal(raw, &state); err != nil || !state.CanRetry {
		t.Fatalf("state: %s %v", raw, err)
	}
	s.api.expect(http.MethodPost, path+"/retry", nil, 204)
	s.api.expect(http.MethodGet, path+"/attempts", nil, 200)
	s.api.expect(http.MethodGet, path+"/attempts?limit=201", nil, 400)
	s.api.expect(http.MethodPut, "/appointments/"+itoa(id)+"/status", map[string]any{"status": "cancelled"}, 204)
	s.api.expect(http.MethodPost, path+"/retry", nil, 400)
	s.api.expect(http.MethodGet, "/appointments/999999/reminder", nil, 404)
}
