package models

import "time"

type PublicBooking struct {
	CompanyID  int       `json:"company_id"`
	EmployeeID int       `json:"employee_id"`
	ServiceID  int       `json:"service_id"`
	StartsAt   time.Time `json:"starts_at"`
	Name       string    `json:"name"`
	Phone      string    `json:"phone"`
	Comment    string    `json:"comment"`
}
