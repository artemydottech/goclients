package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/artemydottech/goclients/internal/models"
)

type PaymentRepo interface {
	AddPaymentEntry(context.Context, int, models.PaymentRequest) (models.PaymentResult, error)
	GetPaymentLedger(context.Context, int, models.Page) (models.PaymentLedger, error)
	GetPayment(context.Context, int64) (models.PaymentEntry, error)
}

type PaymentService struct{ repo PaymentRepo }

func NewPaymentService(r PaymentRepo) *PaymentService { return &PaymentService{repo: r} }

func preparePayment(p models.PaymentRequest) (models.PaymentRequest, error) {
	if err := p.Validate(); err != nil {
		return p, err
	}
	if p.Key == "" {
		var bytes [16]byte
		if _, err := rand.Read(bytes[:]); err != nil {
			return p, err
		}
		p.Key = hex.EncodeToString(bytes[:])
	}
	return p, nil
}

func (s *PaymentService) Pay(ctx context.Context, id int, p models.PaymentRequest) (models.PaymentResult, error) {
	if id <= 0 {
		return models.PaymentResult{}, models.Invalid("invalid appointment id")
	}
	p.Kind = "payment"
	p.RefundOf = 0
	p, err := preparePayment(p)
	if err != nil {
		return models.PaymentResult{}, err
	}
	return s.repo.AddPaymentEntry(ctx, id, p)
}

func (s *PaymentService) Refund(ctx context.Context, id int64, p models.PaymentRequest) (models.PaymentResult, error) {
	if id <= 0 {
		return models.PaymentResult{}, models.Invalid("invalid payment id")
	}
	original, err := s.repo.GetPayment(ctx, id)
	if err != nil {
		return models.PaymentResult{}, err
	}
	if original.Kind != "payment" {
		return models.PaymentResult{}, models.Invalid("only a payment can be refunded")
	}
	p.Kind = "refund"
	p.RefundOf = id
	p.Method = original.Method
	p, err = preparePayment(p)
	if err != nil {
		return models.PaymentResult{}, err
	}
	return s.repo.AddPaymentEntry(ctx, original.AppointmentID, p)
}

func (s *PaymentService) Ledger(ctx context.Context, id int, page models.Page) (models.PaymentLedger, error) {
	if id <= 0 {
		return models.PaymentLedger{}, models.Invalid("invalid appointment id")
	}
	if err := page.Validate(); err != nil {
		return models.PaymentLedger{}, err
	}
	return s.repo.GetPaymentLedger(ctx, id, page)
}

func (s *PaymentService) Get(ctx context.Context, id int64) (models.PaymentEntry, error) {
	if id <= 0 {
		return models.PaymentEntry{}, models.Invalid("invalid payment id")
	}
	return s.repo.GetPayment(ctx, id)
}
