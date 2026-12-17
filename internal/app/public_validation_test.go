package app

import (
	"strings"
	"testing"
)

func TestRejectedGuestBookings(t *testing.T) {
	cases := []struct {
		name, field string
		value       any
	}{
		{"overlong Unicode name", "name", strings.Repeat("😀", 201)},
		{"blank name", "name", " "},
		{"empty name", "name", ""},
		{"null name", "name", nil},
		{"numeric name", "name", 123},
		{"object name", "name", map[string]any{}},
		{"array name", "name", []string{}},
		{"boolean name", "name", true},
		{"short phone", "phone", "123456789"},
		{"overlong phone", "phone", "1234567890123456"},
		{"null phone", "phone", nil},
		{"numeric phone", "phone", 1234567890},
		{"fullwidth phone", "phone", "１２３４５６７８９０"},
		{"Arabic Indic phone", "phone", "١٢٣٤٥٦٧٨٩٠"},
		{"punctuation only phone", "phone", "+()-"},
		{"blank phone", "phone", " "},
		{"array phone", "phone", []string{}},
		{"object phone", "phone", map[string]any{}},
		{"boolean phone", "phone", false},
		{"overlong Unicode comment", "comment", strings.Repeat("😀", 1001)},
		{"numeric comment", "comment", 12},
		{"array comment", "comment", []string{}},
		{"object comment", "comment", map[string]any{}},
		{"boolean comment", "comment", true},
		{"missing offset starts_at", "starts_at", "2030-01-01T10:00:00"},
		{"impossible date starts_at", "starts_at", "2030-02-29T10:00:00Z"},
		{"zero starts_at", "starts_at", "0001-01-01T00:00:00Z"},
		{"past starts_at", "starts_at", "2000-01-01T00:00:00Z"},
		{"invalid hour starts_at", "starts_at", "2030-01-01T25:00:00Z"},
		{"invalid minute starts_at", "starts_at", "2030-01-01T10:60:00Z"},
		{"date only starts_at", "starts_at", "2030-01-01"},
		{"null starts_at", "starts_at", nil},
		{"numeric starts_at", "starts_at", 123},
		{"boolean starts_at", "starts_at", false},
		{"array starts_at", "starts_at", []string{}},
		{"object starts_at", "starts_at", map[string]any{}},
		{"zero company_id", "company_id", 0},
		{"negative company_id", "company_id", -1},
		{"fractional company_id", "company_id", 1.5},
		{"numeric string company_id", "company_id", "1"},
		{"null company_id", "company_id", nil},
		{"boolean company_id", "company_id", true},
		{"array company_id", "company_id", []int{1}},
		{"object company_id", "company_id", map[string]any{}},
		{"overflow company_id", "company_id", 1e30},
		{"zero employee_id", "employee_id", 0},
		{"negative employee_id", "employee_id", -1},
		{"fractional employee_id", "employee_id", 1.5},
		{"numeric string employee_id", "employee_id", "1"},
		{"null employee_id", "employee_id", nil},
		{"boolean employee_id", "employee_id", true},
		{"array employee_id", "employee_id", []int{1}},
		{"object employee_id", "employee_id", map[string]any{}},
		{"overflow employee_id", "employee_id", 1e30},
		{"zero service_id", "service_id", 0},
		{"negative service_id", "service_id", -1},
		{"fractional service_id", "service_id", 1.5},
		{"numeric string service_id", "service_id", "1"},
		{"null service_id", "service_id", nil},
		{"boolean service_id", "service_id", true},
		{"array service_id", "service_id", []int{1}},
		{"object service_id", "service_id", map[string]any{}},
		{"overflow service_id", "service_id", 1e30},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newSalon(t)
			before := s.api.expect("GET", "/clients", nil, 200)
			body := publicInput(s)
			body["phone"] = "79990000001"
			body[tc.field] = tc.value
			contractError(t, s.api.expect("POST", "/bookings", body, 400))
			contractUnchanged(t, before, s.api.expect("GET", "/clients", nil, 200))
			contractUnchanged(t, []byte("[]"), s.api.expect("GET", "/appointments", nil, 200))
			if !hasSlot(s.slots(), s.at(10, 0)) {
				t.Fatal("invalid booking consumed a slot")
			}
		})
	}
}
