package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"subsAPI/internal/domain"
	"subsAPI/internal/domain/entity"
)

type SubscriptionServiceImpl struct {
	repo SubscriptionRepo
}

func NewSubscriptionService(repo SubscriptionRepo) *SubscriptionServiceImpl {
	return &SubscriptionServiceImpl{repo: repo}
}

func (s *SubscriptionServiceImpl) Create(ctx context.Context, sub entity.Subscription) (entity.Subscription, error) {
	sub.ID = uuid.New()

	if sub.Price <= 0 {
		return entity.Subscription{}, fmt.Errorf("create sub: %w", domain.ErrPriceNotPositive)
	}
	if sub.ServiceName == "" {
		return entity.Subscription{}, fmt.Errorf("create sub: %w", domain.ErrServiceNameRequired)
	}

	created, err := s.repo.Create(ctx, sub)
	if err != nil {
		return entity.Subscription{}, fmt.Errorf("create subscription: %w", err)
	}

	return created, nil
}

func (s *SubscriptionServiceImpl) Get(ctx context.Context, id uuid.UUID) (entity.Subscription, error) {
	return s.repo.Get(ctx, id)
}

func (s *SubscriptionServiceImpl) Update(ctx context.Context, sub entity.Subscription) error {
	if sub.Price <= 0 {
		return fmt.Errorf("update sub: %w", domain.ErrPriceNotPositive)
	}
	if sub.ServiceName == "" {
		return fmt.Errorf("update sub: %w", domain.ErrServiceNameRequired)
	}

	return s.repo.Update(ctx, sub)
}

func (s *SubscriptionServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionServiceImpl) List(ctx context.Context, filter domain.SubscriptionFilter) ([]entity.Subscription, error) {
	return s.repo.List(ctx, filter)
}

func (s *SubscriptionServiceImpl) TotalCost(ctx context.Context, filter domain.CostFilter) (int, error) {
	if filter.From.After(filter.To) {
		return 0, fmt.Errorf("get total cost: %w", domain.ErrInvalidPeriod)
	}

	subs, err := s.repo.ListByPeriod(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("get total cost: %w", err)
	}

	total := 0
	for _, sub := range subs {
		months := countMonths(sub, filter.From, filter.To)
		total += sub.Price * months
	}

	return total, nil
}

func countMonths(sub entity.Subscription, from, to time.Time) int {
	start := sub.StartDate
	if start.Before(from) {
		start = from
	}

	end := to
	if sub.ExpirationDate != nil && sub.ExpirationDate.Before(to) {
		end = *sub.ExpirationDate
	}

	if start.After(end) {
		return 0
	}

	months := (end.Year()-start.Year())*12 + int(end.Month()) - int(start.Month()) + 1
	return months
}
