package service

import (
	"context"

	"github.com/artemydottech/goclients/internal/models"
)

type BookingPolicyReader interface {
	Get(context.Context, int) (models.BookingPolicy, error)
}

type BookingPolicyRepo interface {
	BookingPolicyReader
	Put(context.Context, models.BookingPolicy) error
}

type BookingPolicyService struct {
	repo      BookingPolicyRepo
	companies CompanyLookup
}

func NewBookingPolicyService(r BookingPolicyRepo, c CompanyLookup) *BookingPolicyService {
	return &BookingPolicyService{repo: r, companies: c}
}

func (s *BookingPolicyService) Get(ctx context.Context, id int) (models.BookingPolicy, error) {
	if id <= 0 {
		return models.BookingPolicy{}, models.Invalid("invalid company id")
	}
	if _, err := s.companies.GetCompanyById(ctx, id); err != nil {
		return models.BookingPolicy{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *BookingPolicyService) Put(ctx context.Context, id int, p models.BookingPolicy) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	p.CompanyID = id
	return s.repo.Put(ctx, p)
}

func readBookingPolicy(ctx context.Context, readers []BookingPolicyReader, id int) (models.BookingPolicy, error) {
	if len(readers) == 0 {
		return models.BookingPolicy{CompanyID: id}, nil
	}
	return readers[0].Get(ctx, id)
}
