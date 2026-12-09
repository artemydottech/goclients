package app

import (
	"encoding/json"
	"github.com/artemydottech/goclients/internal/models"
	"testing"
)

func publicInput(s salon) map[string]any {
	return map[string]any{"company_id": s.companyID, "employee_id": s.employeeID, "service_id": s.serviceID, "starts_at": s.at(10, 0), "name": "Guest", "phone": "79990000000", "comment": "Window seat"}
}

func TestPublicBooking(t *testing.T) {
	for _, phone := range []string{"89990000000", "9990000000", "+7 (999) 000-00-00", "19990000000"} {
		t.Run(phone, func(t *testing.T) {
			s := newSalon(t)
			b := publicInput(s)
			b["phone"] = phone
			b["status"] = "completed"
			b["client_id"] = 999
			raw := s.api.expect("POST", "/bookings", b, 201)
			var response map[string]int
			if err := json.Unmarshal(raw, &response); err != nil || len(response) != 1 || response["id"] <= 0 {
				t.Fatal(string(raw))
			}
			var a models.Appointment
			raw = s.api.expect("GET", "/appointments/"+itoa(response["id"]), nil, 200)
			if err := json.Unmarshal(raw, &a); err != nil || a.Status != "pending" || a.Comment != "Window seat" || (a.ClientID == s.clientID) != (phone != "19990000000") {
				t.Fatal(string(raw))
			}
			if hasSlot(s.slots(), s.at(10, 0)) {
				t.Fatal("booked slot still available")
			}
		})
	}
}
