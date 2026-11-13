package models

import (
	"testing"
)

func TestBookingPolicyValidation(t *testing.T) {
	for _, p := range []BookingPolicy{{MinLeadMinutes: -1}, {MinLeadMinutes: 43201}, {MaxAdvanceDays: 731}, {CancelNoticeMinutes: -1}, {RescheduleNoticeMinutes: 43201}, {MinLeadMinutes: 3000, MaxAdvanceDays: 1}} {
		if p.Validate() == nil {
			t.Fatalf("accepted %+v", p)
		}
	}
	if err := (BookingPolicy{}).Validate(); err != nil {
		t.Fatal(err)
	}
}
