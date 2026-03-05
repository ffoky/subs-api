package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"subsAPI/internal/application/mocks"
	"subsAPI/internal/domain"
	"subsAPI/internal/domain/entity"
)

func TestCreate_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockSubscriptionRepo(ctrl)

	repo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, sub entity.Subscription) (entity.Subscription, error) {
			return sub, nil
		})

	svc := NewSubscriptionService(repo)

	sub, err := svc.Create(context.Background(), entity.Subscription{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      uuid.New(),
		StartDate:   time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, sub.ID)
	assert.Equal(t, 400, sub.Price)
}

func TestCreate_NegativePrice(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockSubscriptionRepo(ctrl)

	svc := NewSubscriptionService(repo)

	_, err := svc.Create(context.Background(), entity.Subscription{
		ServiceName: "Test",
		Price:       -100,
		UserID:      uuid.New(),
		StartDate:   time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	})

	assert.ErrorIs(t, err, domain.ErrPriceNotPositive)
}

func TestCreate_EmptyServiceName(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockSubscriptionRepo(ctrl)

	svc := NewSubscriptionService(repo)

	_, err := svc.Create(context.Background(), entity.Subscription{
		ServiceName: "",
		Price:       400,
		UserID:      uuid.New(),
		StartDate:   time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	})

	assert.ErrorIs(t, err, domain.ErrServiceNameRequired)
}

func TestTotalCost_InvalidPeriod(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockSubscriptionRepo(ctrl)

	svc := NewSubscriptionService(repo)

	_, err := svc.TotalCost(context.Background(), domain.CostFilter{
		From: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	})

	assert.ErrorIs(t, err, domain.ErrInvalidPeriod)
}

func TestTotalCost_MultipleSubscriptions(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockSubscriptionRepo(ctrl)

	exp := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)

	repo.EXPECT().
		ListByPeriod(gomock.Any(), gomock.Any()).
		Return([]entity.Subscription{
			{
				Price:     400,
				StartDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			{
				Price:          300,
				StartDate:      time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
				ExpirationDate: &exp,
			},
		}, nil)

	svc := NewSubscriptionService(repo)

	total, err := svc.TotalCost(context.Background(), domain.CostFilter{
		From: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NoError(t, err)
	assert.Equal(t, 400*12+300*4, total)
}

func TestTotalCost_SubscriptionStartsBeforePeriod(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockSubscriptionRepo(ctrl)

	repo.EXPECT().
		ListByPeriod(gomock.Any(), gomock.Any()).
		Return([]entity.Subscription{
			{
				Price:     500,
				StartDate: time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
			},
		}, nil)

	svc := NewSubscriptionService(repo)

	total, err := svc.TotalCost(context.Background(), domain.CostFilter{
		From: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NoError(t, err)
	assert.Equal(t, 500*3, total)
}
