package models

import (
	"testing"
	"time"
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

func TestBookingPolicyTimeBoundariesAndDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 7, 12, 0, 0, 0, loc)
	p := BookingPolicy{MinLeadMinutes: 30, MaxAdvanceDays: 1, CancelNoticeMinutes: 60, RescheduleNoticeMinutes: 60}
	if p.AllowsBooking(now.Add(29*time.Minute), now, loc) || !p.AllowsBooking(now.Add(30*time.Minute), now, loc) {
		t.Fatal("lead boundary")
	}
	end := now.AddDate(0, 0, 1)
	if !p.AllowsBooking(end, now, loc) || p.AllowsBooking(end.Add(time.Second), now, loc) {
		t.Fatal("calendar horizon")
	}
	if end.Sub(now) != 23*time.Hour {
		t.Fatal("fixture does not cross DST")
	}
	start := now.Add(time.Hour)
	if !p.AllowsCancellation(start, now) || p.AllowsCancellation(start, now.Add(time.Second)) || !p.AllowsReschedule(start, now) {
		t.Fatal("notice boundary")
	}
}
