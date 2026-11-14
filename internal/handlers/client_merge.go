package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/artemydottech/goclients/internal/models"
)

type ClientMerger interface {
	Preview(context.Context, int, models.ClientMergeRequest) (models.ClientMergePreview, error)
	Merge(context.Context, int, models.ClientMergeRequest) (models.ClientMergeResult, error)
	History(context.Context, int, models.Page) ([]models.ClientMergeEvent, error)
}

type ClientMergeHandler struct{ service ClientMerger }

func NewClientMergeHandler(s ClientMerger) *ClientMergeHandler {
	return &ClientMergeHandler{service: s}
}

func mergeError(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	var invalid models.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, 400, err.Error())
	case errors.Is(err, models.ErrNotFound):
		writeError(w, 404, "client not found")
	default:
		slog.ErrorContext(r.Context(), "client merge failed", "err", err)
		writeError(w, 500, "failed to merge clients")
	}
	return true
}

func (h *ClientMergeHandler) Preview(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body models.ClientMergeRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	result, err := h.service.Preview(r.Context(), id, body)
	if !mergeError(w, r, err) {
		writeJSON(w, result)
	}
}

func (h *ClientMergeHandler) Merge(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body models.ClientMergeRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	result, err := h.service.Merge(r.Context(), id, body)
	if !mergeError(w, r, err) {
		writeJSON(w, result)
	}
}

func (h *ClientMergeHandler) History(w http.ResponseWriter, r *http.Request) {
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
	events, err := h.service.History(r.Context(), id, page)
	if !mergeError(w, r, err) {
		writeJSON(w, events)
	}
}
