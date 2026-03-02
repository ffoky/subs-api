package application

import (
	"context"

	"github.com/google/uuid"

	"subsAPI/internal/domain"
	"subsAPI/internal/domain/entity"
)

//go:generate mockgen -source=interfaces.go -destination=mocks/mock_repo.go -package=mocks

type SubscriptionRepo interface {
	Create(ctx context.Context, sub entity.Subscription) (entity.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (entity.Subscription, error)
	Update(ctx context.Context, sub entity.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter domain.SubscriptionFilter) ([]entity.Subscription, error)
	ListByPeriod(ctx context.Context, filter domain.CostFilter) ([]entity.Subscription, error)
}
