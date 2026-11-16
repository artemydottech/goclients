package service

import (
	"context"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

type ReminderStateRepo interface {
	GetReminderState(context.Context, int) (models.ReminderState, error)
	GetReminderAttempts(context.Context, int, models.Page) ([]models.ReminderAttempt, error)
	QueueReminder(context.Context, int, time.Time) error
}

type ReminderStateService struct {
	repo ReminderStateRepo
	now  func() time.Time
}

func NewReminderStateService(r ReminderStateRepo) *ReminderStateService {
	return &ReminderStateService{repo: r, now: time.Now}
}

func (s *ReminderStateService) State(ctx context.Context, id int) (models.ReminderState, error) {
	if id <= 0 {
		return models.ReminderState{}, models.Invalid("invalid appointment id")
	}
	state, err := s.repo.GetReminderState(ctx, id)
	if err != nil {
		return state, err
	}
	state.CanRetry = state.Status.Active() && state.StartsAt.After(s.now())
	return state, nil
}

func (s *ReminderStateService) Attempts(ctx context.Context, id int, page models.Page) ([]models.ReminderAttempt, error) {
	if err := page.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.State(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.GetReminderAttempts(ctx, id, page)
}

func (s *ReminderStateService) Retry(ctx context.Context, id int) error {
	state, err := s.State(ctx, id)
	if err != nil {
		return err
	}
	if !state.CanRetry {
		return models.Invalid("only future active appointments can be queued")
	}
	return s.repo.QueueReminder(ctx, id, s.now())
}
