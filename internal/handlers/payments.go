package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/artemydottech/goclients/internal/models"
)

type PaymentManager interface {
	Pay(context.Context, int, models.PaymentRequest) (models.PaymentResult, error)
	Refund(context.Context, int64, models.PaymentRequest) (models.PaymentResult, error)
	Ledger(context.Context, int, models.Page) (models.PaymentLedger, error)
	Get(context.Context, int64) (models.PaymentEntry, error)
}

type PaymentHandler struct{ service PaymentManager }

func NewPaymentHandler(s PaymentManager) *PaymentHandler { return &PaymentHandler{service: s} }

func paymentError(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	var invalid models.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, 400, err.Error())
	case errors.Is(err, models.ErrNotFound):
		writeError(w, 404, "appointment or payment not found")
	case errors.Is(err, models.ErrConflict):
		writeError(w, 409, "Idempotency-Key was used for a different payment")
	default:
		slog.ErrorContext(r.Context(), "payment failed", "err", err)
		writeError(w, 500, "failed to load or save payment")
	}
	return true
}

func (h *PaymentHandler) Ledger(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	page, ok := parsePage(w, r)
	if !ok {
		return
	}
	if page.Limit == 0 {
		page.Limit = 50
	}
	result, err := h.service.Ledger(r.Context(), id, page)
	if !paymentError(w, r, err) {
		writeJSON(w, result)
	}
}

func (h *PaymentHandler) Pay(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var p models.PaymentRequest
	if !decodeJSON(w, r, &p) {
		return
	}
	p.Key = r.Header.Get("Idempotency-Key")
	if _, present := r.Header["Idempotency-Key"]; present && p.Key == "" {
		writeError(w, http.StatusBadRequest, "Idempotency-Key cannot be empty")
		return
	}
	result, err := h.service.Pay(r.Context(), id, p)
	if !paymentError(w, r, err) {
		writeStatusJSON(w, 201, result)
	}
}

func (h *PaymentHandler) Refund(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var p models.PaymentRequest
	if !decodeJSON(w, r, &p) {
		return
	}
	p.Key = r.Header.Get("Idempotency-Key")
	if _, present := r.Header["Idempotency-Key"]; present && p.Key == "" {
		writeError(w, http.StatusBadRequest, "Idempotency-Key cannot be empty")
		return
	}
	result, err := h.service.Refund(r.Context(), int64(id), p)
	if !paymentError(w, r, err) {
		writeStatusJSON(w, 201, result)
	}
}

func (h *PaymentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	entry, err := h.service.Get(r.Context(), int64(id))
	if !paymentError(w, r, err) {
		writeJSON(w, entry)
	}
}
