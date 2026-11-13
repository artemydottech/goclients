package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/artemydottech/goclients/internal/models"
)

type PolicyManager interface {
	Get(context.Context, int) (models.BookingPolicy, error)
	Put(context.Context, int, models.BookingPolicy) error
}

type BookingPolicyHandler struct{ service PolicyManager }

func NewBookingPolicyHandler(s PolicyManager) *BookingPolicyHandler {
	return &BookingPolicyHandler{service: s}
}

func policyError(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	var invalid models.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, 400, err.Error())
	case errors.Is(err, models.ErrNotFound):
		writeError(w, 404, "company not found")
	default:
		slog.ErrorContext(r.Context(), "booking policy failed", "err", err)
		writeError(w, 500, "failed to load or save policy")
	}
	return true
}

func (h *BookingPolicyHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := h.service.Get(r.Context(), id)
	if !policyError(w, r, err) {
		writeJSON(w, p)
	}
}

func (h *BookingPolicyHandler) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var input struct {
		Min    *int `json:"min_lead_minutes"`
		Max    *int `json:"max_advance_days"`
		Cancel *int `json:"cancel_notice_minutes"`
		Move   *int `json:"reschedule_notice_minutes"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.Min == nil || input.Max == nil || input.Cancel == nil || input.Move == nil {
		writeError(w, 400, "all four policy fields are required")
		return
	}
	err := h.service.Put(r.Context(), id, models.BookingPolicy{MinLeadMinutes: *input.Min, MaxAdvanceDays: *input.Max, CancelNoticeMinutes: *input.Cancel, RescheduleNoticeMinutes: *input.Move})
	if !policyError(w, r, err) {
		w.WriteHeader(204)
	}
}
