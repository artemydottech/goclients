package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func TestAppointmentPaginationAfterFiltering(t *testing.T) {
	s := newSalon(t)
	last := s.mustBook(s.at(11, 0))
	first := s.mustBook(s.at(9, 0))
	middle := s.mustBook(s.at(10, 0))

	for _, query := range []string{
		"",
		"client_id=" + itoa(s.clientID),
		"employee_id=" + itoa(s.employeeID) + "&from=" + s.at(9, 0).Format(time.RFC3339) + "&to=" + s.at(12, 0).Format(time.RFC3339),
	} {
		for _, tc := range []struct {
			page string
			want []int
		}{
			{"", []int{first, middle, last}},
			{"limit=1&offset=1", []int{middle}},
			{"offset=1", []int{middle, last}},
			{"limit=2", []int{first, middle}},
			{"limit=1&offset=3", []int{}},
		} {
			t.Run(query+"/"+tc.page, func(t *testing.T) {
				raw := s.api.expect("GET", "/appointments?"+query+"&"+tc.page, nil, 200)
				var appointments []models.Appointment
				if err := json.Unmarshal(raw, &appointments); err != nil {
					t.Fatal(err)
				}
				if appointments == nil || len(appointments) != len(tc.want) {
					t.Fatalf("page: %s, want IDs %v", raw, tc.want)
				}
				for i, id := range tc.want {
					if appointments[i].ID != id {
						t.Fatalf("page: %s, want IDs %v", raw, tc.want)
					}
				}
			})
		}
	}
}

func TestAppointmentPaginationKeepsOtherClientsOut(t *testing.T) {
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	other := s.api.create("/clients", map[string]any{"company_id": s.companyID, "name": "Other", "phone": "79990000002"})
	raw := s.api.expect("GET", "/appointments?client_id="+itoa(other)+"&limit=1", nil, 200)
	if string(raw) != "[]\n" {
		t.Fatalf("appointment %d leaked into another client's page: %s", id, raw)
	}
}

func TestAppointmentPaginationOrdersEqualTimesByID(t *testing.T) {
	s := newSalon(t)
	first := s.mustBook(s.at(10, 0))
	employee := s.api.create("/employees", map[string]any{"company_id": s.companyID, "name": "Second", "surname": "Employee"})
	path := "/employees/" + itoa(employee)
	s.api.expect("PUT", path+"/services", map[string]any{"service_ids": []int{s.serviceID}}, 204)
	s.api.expect("PUT", path+"/schedule", map[string]any{"days": []map[string]any{
		{"weekday": int(s.day.Weekday()), "starts_at": "09:00", "ends_at": "18:00"},
	}}, 204)
	second := s.api.create("/appointments", map[string]any{
		"client_id": s.clientID, "employee_id": employee,
		"service_id": s.serviceID, "starts_at": s.at(10, 0),
	})
	for offset, want := range []int{first, second} {
		raw := s.api.expect("GET", "/appointments?limit=1&offset="+itoa(offset), nil, 200)
		var appointments []models.Appointment
		if err := json.Unmarshal(raw, &appointments); err != nil {
			t.Fatal(err)
		}
		if len(appointments) != 1 || appointments[0].ID != want {
			t.Fatalf("unstable page %d: %s, want appointment %d", offset, raw, want)
		}
	}
}
