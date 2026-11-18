package service

import (
	"context"
	"errors"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

const defaultSlotStep int = 15

type Schedule interface {
	WorkingDay(ctx context.Context, employeeID, weekday int) (models.WorkingDay, bool, error)
}

type Calendar interface {
	GetAppointmentsByEmployee(ctx context.Context, employeeID int, from, to time.Time, page models.Page) ([]models.Appointment, error)
}

type SlotsService struct {
	schedule    Schedule
	calendar    Calendar
	employees   EmployeeLookup
	services    ServiceLookup
	assignments Assignments
	companies   CompanyLookup
	timeOff     TimeOffCalendar
	now         func() time.Time
	policies    []BookingPolicyReader
}

type CompanyLookup interface {
	GetCompanyById(ctx context.Context, id int) (models.Company, error)
}

func NewSlotsService(
	schedule Schedule,
	calendar Calendar,
	employees EmployeeLookup,
	services ServiceLookup,
	assignments Assignments,
	companies CompanyLookup,
	timeOff TimeOffCalendar,
	policies ...BookingPolicyReader,
) *SlotsService {
	return &SlotsService{
		schedule:    schedule,
		calendar:    calendar,
		employees:   employees,
		services:    services,
		assignments: assignments,
		companies:   companies,
		timeOff:     timeOff,
		now:         time.Now,
		policies:    policies,
	}
}

func (s *SlotsService) FreeSlots(ctx context.Context, employeeID, serviceID int, date time.Time, step int) ([]time.Time, error) {
	if step > 1440 {
		return nil, models.Invalid("step cannot exceed 1440 minutes")
	}

	if step <= 0 {
		step = defaultSlotStep
	}

	employee, err := s.employees.GetEmployeeById(ctx, employeeID)
	if errors.Is(err, models.ErrNotFound) {
		return nil, models.Invalid("employee %d not found", employeeID)
	}
	if err != nil {
		return nil, err
	}

	item, err := s.services.GetServiceById(ctx, serviceID)
	if errors.Is(err, models.ErrNotFound) {
		return nil, models.Invalid("service %d not found", serviceID)
	}
	if err != nil {
		return nil, err
	}

	if item.CompanyID != employee.CompanyID {
		return nil, models.Invalid("employee and service must belong to the same company")
	}
	if item.Duration <= 0 || item.Duration > maxServiceDuration {
		return nil, models.Invalid("service duration must be between 1 and 1440 minutes")
	}

	performs, err := s.assignments.EmployeePerformsService(ctx, employeeID, serviceID)
	if err != nil {
		return nil, err
	}
	if !performs {
		return nil, models.Invalid("employee %d does not provide service %d", employeeID, serviceID)
	}

	loc, err := companyLocation(ctx, s.companies, employee.CompanyID)
	if err != nil {
		return nil, err
	}

	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, loc)

	opens, closes, breaks, isWorkingDay, err := workingWindow(ctx, s.schedule, employeeID, day)
	if err != nil {
		return nil, err
	}
	if !isWorkingDay {
		return []time.Time{}, nil
	}

	booked, err := s.calendar.GetAppointmentsByEmployee(ctx, employeeID, day, day.AddDate(0, 0, 1), models.Page{})
	if err != nil {
		return nil, err
	}

	absences, err := s.timeOff.GetTimeOffInRange(ctx, employeeID, day, day.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	absences = append(absences, breaks...)

	duration := time.Duration(item.Duration) * time.Minute
	now := s.now()
	policy, err := readBookingPolicy(ctx, s.policies, employee.CompanyID)
	if err != nil {
		return nil, err
	}
	slots := []time.Time{}

	stepDuration := time.Duration(step) * time.Minute

	for start := opens; !start.Add(duration).After(closes); start = start.Add(stepDuration) {
		if !start.After(now) || !policy.AllowsBooking(start, now, loc) {
			continue
		}

		end := start.Add(duration)
		if !overlapsAny(start, end, booked) && !overlapsTimeOff(start, end, absences) {
			slots = append(slots, start)
		}
	}

	return slots, nil
}

func overlapsAny(from, to time.Time, booked []models.Appointment) bool {
	for _, appointment := range booked {
		if !appointment.Status.Blocks() {
			continue
		}

		if from.Before(appointment.EndsAt) && to.After(appointment.StartsAt) {
			return true
		}
	}

	return false
}

func workingWindow(ctx context.Context, schedule Schedule, employeeID int, day time.Time) (time.Time, time.Time, []models.TimeOff, bool, error) {
	working, isWorkingDay, err := schedule.WorkingDay(ctx, employeeID, int(day.Weekday()))
	if err != nil || !isWorkingDay {
		return time.Time{}, time.Time{}, nil, false, err
	}

	atMinute := func(value string) (time.Time, error) {
		minute, err := models.ParseDayTime(value)
		if err != nil {
			return time.Time{}, err
		}
		return time.Date(day.Year(), day.Month(), day.Day(), 0, minute, 0, 0, day.Location()), nil
	}

	opens, err := atMinute(working.StartsAt)
	if err != nil {
		return time.Time{}, time.Time{}, nil, false, err
	}

	closes, err := atMinute(working.EndsAt)
	if err != nil {
		return time.Time{}, time.Time{}, nil, false, err
	}

	if !working.HasBreak() {
		return opens, closes, nil, true, nil
	}

	breakStarts, err := atMinute(working.BreakStartsAt)
	if err != nil {
		return time.Time{}, time.Time{}, nil, false, err
	}

	breakEnds, err := atMinute(working.BreakEndsAt)
	if err != nil {
		return time.Time{}, time.Time{}, nil, false, err
	}

	breaks := []models.TimeOff{{EmployeeID: employeeID, StartsAt: breakStarts, EndsAt: breakEnds, Reason: "break"}}

	return opens, closes, breaks, true, nil
}

func companyLocation(ctx context.Context, companies CompanyLookup, companyID int) (*time.Location, error) {
	company, err := companies.GetCompanyById(ctx, companyID)
	if err != nil {
		return nil, err
	}

	return company.Location()
}
