package service

import (
	"context"
	"strings"

	"github.com/artemydottech/goclients/internal/models"
)

type ClientMergeRepo interface {
	PreviewMerge(context.Context, int, int) (models.ClientMergePreview, error)
	Merge(context.Context, int, models.ClientMergeRequest) (models.ClientMergeResult, error)
	GetMergeHistory(context.Context, int, models.Page) ([]models.ClientMergeEvent, error)
}

type ClientMergeService struct {
	repo    ClientMergeRepo
	clients ClientLookup
}

func NewClientMergeService(r ClientMergeRepo, c ClientLookup) *ClientMergeService {
	return &ClientMergeService{repo: r, clients: c}
}

func (s *ClientMergeService) Preview(ctx context.Context, source int, r models.ClientMergeRequest) (models.ClientMergePreview, error) {
	if err := r.Validate(source); err != nil {
		return models.ClientMergePreview{}, err
	}
	return s.repo.PreviewMerge(ctx, source, r.TargetID)
}

func (s *ClientMergeService) Merge(ctx context.Context, source int, r models.ClientMergeRequest) (models.ClientMergeResult, error) {
	if err := r.Validate(source); err != nil {
		return models.ClientMergeResult{}, err
	}
	r.Reason = strings.TrimSpace(r.Reason)
	return s.repo.Merge(ctx, source, r)
}

func (s *ClientMergeService) History(ctx context.Context, id int, page models.Page) ([]models.ClientMergeEvent, error) {
	if err := page.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.clients.GetClientById(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.GetMergeHistory(ctx, id, page)
}
