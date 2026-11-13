package service

import (
	"context"
	"errors"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

type policyRepoStub struct {
	saved models.BookingPolicy
	err   error
}

func (r *policyRepoStub) Get(context.Context, int) (models.BookingPolicy, error) {
	return r.saved, r.err
}

func (r *policyRepoStub) Put(_ context.Context, p models.BookingPolicy) error {
	r.saved = p
	return r.err
}

func TestPolicyServiceValidatesAndUsesPathCompany(t *testing.T) {
	r := &policyRepoStub{}
	s := NewBookingPolicyService(r, utcCompany)
	if err := s.Put(context.Background(), 10, models.BookingPolicy{CompanyID: 999, MinLeadMinutes: 15}); err != nil || r.saved.CompanyID != 10 {
		t.Fatalf("ownership: %+v %v", r.saved, err)
	}
	if err := s.Put(context.Background(), 10, models.BookingPolicy{MinLeadMinutes: -1}); err == nil {
		t.Fatal("invalid policy accepted")
	}
	r.err = errors.New("storage")
	if _, err := s.Get(context.Background(), 10); !errors.Is(err, r.err) {
		t.Fatal(err)
	}
}
