package models

import "time"

type BookingPolicy struct {
	CompanyID               int `json:"company_id"`
	MinLeadMinutes          int `json:"min_lead_minutes"`
	MaxAdvanceDays          int `json:"max_advance_days"`
	CancelNoticeMinutes     int `json:"cancel_notice_minutes"`
	RescheduleNoticeMinutes int `json:"reschedule_notice_minutes"`
}

func (p BookingPolicy) Validate() error {
	if p.MinLeadMinutes < 0 || p.MinLeadMinutes > 43200 || p.CancelNoticeMinutes < 0 || p.CancelNoticeMinutes > 43200 || p.RescheduleNoticeMinutes < 0 || p.RescheduleNoticeMinutes > 43200 {
		return Invalid("notice periods must be between 0 and 43200 minutes")
	}
	if p.MaxAdvanceDays < 0 || p.MaxAdvanceDays > 730 {
		return Invalid("max_advance_days must be between 0 and 730")
	}
	if p.MaxAdvanceDays > 0 && p.MinLeadMinutes > p.MaxAdvanceDays*1440 {
		return Invalid("minimum lead exceeds booking horizon")
	}
	return nil
}

func (p BookingPolicy) AllowsBooking(start, now time.Time, loc *time.Location) bool {
	if start.Before(now.Add(time.Duration(p.MinLeadMinutes) * time.Minute)) {
		return false
	}
	return p.MaxAdvanceDays == 0 || !start.After(now.In(loc).AddDate(0, 0, p.MaxAdvanceDays))
}

func (p BookingPolicy) AllowsCancellation(start, now time.Time) bool {
	return p.CancelNoticeMinutes == 0 || !now.After(start.Add(-time.Duration(p.CancelNoticeMinutes)*time.Minute))
}

func (p BookingPolicy) AllowsReschedule(start, now time.Time) bool {
	return p.RescheduleNoticeMinutes == 0 || !now.After(start.Add(-time.Duration(p.RescheduleNoticeMinutes)*time.Minute))
}
