package service

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/artemydottech/goclients/internal/models"
)

type PublicBookingService struct {
	clients  ClientRepo
	bookings *IdempotentBookingService
}

func NewPublicBookingService(clients ClientRepo, bookings *IdempotentBookingService) *PublicBookingService {
	return &PublicBookingService{clients: clients, bookings: bookings}
}

func bookingPhones(phone string) []string {
	if len(phone) == 10 {
		phone = "7" + phone
	}
	if len(phone) == 11 && (phone[0] == '7' || phone[0] == '8') {
		return []string{"7" + phone[1:], "8" + phone[1:], phone[1:]}
	}
	return []string{phone}
}

func (s *PublicBookingService) BookPublic(ctx context.Context, key string, b models.PublicBooking) (models.BookingResult, error) {
	var zero models.BookingResult
	if b.CompanyID <= 0 || b.EmployeeID <= 0 || b.ServiceID <= 0 || b.StartsAt.IsZero() || utf8.RuneCountInString(b.Comment) > 1000 {
		return zero, models.Invalid("invalid booking details")
	}
	if key != "" {
		if err := models.ValidateBookingKey(key); err != nil {
			return zero, err
		}
	}
	c, err := validateClient(models.Client{CompanyID: b.CompanyID, Name: b.Name, Phone: b.Phone})
	if err != nil {
		return zero, err
	}
	a := models.Appointment{EmployeeID: b.EmployeeID, ServiceID: b.ServiceID, StartsAt: b.StartsAt, Comment: b.Comment, Status: models.AppointmentPending}
	phones := bookingPhones(c.Phone)
	for _, phone := range phones {
		existing, err := s.clients.GetClientByPhone(ctx, c.CompanyID, phone)
		if err == nil {
			a.ClientID = existing.ID
			return s.bookings.Book(ctx, key, a)
		}
		if !errors.Is(err, models.ErrNotFound) {
			return zero, err
		}
	}
	ap := s.bookings.bookings
	if !b.StartsAt.After(ap.now()) {
		return zero, models.Invalid("booking must be in the future")
	}
	employee, err := ap.employees.GetEmployeeById(ctx, b.EmployeeID)
	if err != nil {
		return zero, err
	}
	item, err := ap.services.GetServiceById(ctx, b.ServiceID)
	if err != nil {
		return zero, err
	}
	if employee.CompanyID != b.CompanyID || item.CompanyID != b.CompanyID {
		return zero, models.Invalid("invalid company for booking")
	}
	c.Phone = phones[0]
	id, err := s.clients.Create(ctx, c)
	if err != nil {
		existing, lookupErr := s.clients.GetClientByPhone(ctx, c.CompanyID, c.Phone)
		if lookupErr != nil {
			return zero, err
		}
		id = int64(existing.ID)
	}
	a.ClientID = int(id)
	return s.bookings.Book(ctx, key, a)
}
