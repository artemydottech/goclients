package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/artemydottech/goclients/internal/models"
)

type ReminderManager interface {
	State(context.Context, int) (models.ReminderState, error)
	Attempts(context.Context, int, models.Page) ([]models.ReminderAttempt, error)
	Retry(context.Context, int) error
}

type ReminderStateHandler struct{ service ReminderManager }

func NewReminderStateHandler(s ReminderManager) *ReminderStateHandler {
	return &ReminderStateHandler{service: s}
}

func reminderError(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	var invalid models.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, 400, err.Error())
	case errors.Is(err, models.ErrNotFound):
		writeError(w, 404, "appointment not found")
	default:
		slog.ErrorContext(r.Context(), "reminder state failed", "err", err)
		writeError(w, 500, "failed to load or queue reminder")
	}
	return true
}

func (h *ReminderStateHandler) State(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s, err := h.service.State(r.Context(), id)
	if !reminderError(w, r, err) {
		writeJSON(w, s)
	}
}

func (h *ReminderStateHandler) Attempts(w http.ResponseWriter, r *http.Request) {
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
	items, err := h.service.Attempts(r.Context(), id, page)
	if !reminderError(w, r, err) {
		writeJSON(w, items)
	}
}

func (h *ReminderStateHandler) Retry(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if !reminderError(w, r, h.service.Retry(r.Context(), id)) {
		w.WriteHeader(204)
	}
}
