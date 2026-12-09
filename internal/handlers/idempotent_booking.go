package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/artemydottech/goclients/internal/models"
)

type IdempotentBooker interface {
	Book(context.Context, string, models.Appointment) (models.BookingResult, error)
}

type IdempotentBookingHandler struct{ service IdempotentBooker }

func NewIdempotentBookingHandler(s IdempotentBooker) *IdempotentBookingHandler {
	return &IdempotentBookingHandler{service: s}
}

func (h *IdempotentBookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.Appointment
	if !decodeJSON(w, r, &input) {
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if _, present := r.Header["Idempotency-Key"]; present && key == "" {
		writeError(w, http.StatusBadRequest, "Idempotency-Key cannot be empty")
		return
	}
	result, err := h.service.Book(r.Context(), key, input)
	writeBookingResult(w, r, result, err)
}

func writeBookingResult(w http.ResponseWriter, r *http.Request, result models.BookingResult, err error) {
	var invalid models.ValidationError
	if errors.As(err, &invalid) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, models.ErrConflict) {
		writeError(w, http.StatusConflict, "Idempotency-Key has already been used for a different request")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "booking failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to save appointment")
		return
	}
	if result.Replayed {
		w.Header().Set("Idempotent-Replayed", "true")
	}
	writeStatusJSON(w, http.StatusCreated, map[string]int64{"id": result.ID})
}

type PublicBooker interface {
	BookPublic(context.Context, string, models.PublicBooking) (models.BookingResult, error)
}

func PublicBooking(s PublicBooker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input models.PublicBooking
		if !decodeJSON(w, r, &input) {
			return
		}
		keys := r.Header.Values("Idempotency-Key")
		if len(keys) > 1 || len(keys) == 1 && keys[0] == "" {
			writeError(w, 400, "invalid Idempotency-Key")
			return
		}
		result, err := s.BookPublic(r.Context(), r.Header.Get("Idempotency-Key"), input)
		if errors.Is(err, models.ErrNotFound) {
			writeError(w, 404, "booking resource not found")
			return
		}
		writeBookingResult(w, r, result, err)
	}
}
