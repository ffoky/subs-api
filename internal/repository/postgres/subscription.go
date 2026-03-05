package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"subsAPI/internal/application"
	"subsAPI/internal/domain"
	"subsAPI/internal/domain/entity"
)

const (
	subTable       = "subscriptions"
	idCol          = "id"
	serviceNameCol = "service_name"
	priceCol       = "price"
	userIdCol      = "user_id"
	startDateCol   = "start_date"
	expDateCol     = "expiration_date"
	updatedAtCol   = "updated_at"
)

type SubscriptionRepoImpl struct {
	pool *pgxpool.Pool
}

var _ application.SubscriptionRepo = (*SubscriptionRepoImpl)(nil)

func NewSubscriptionRepoImpl(pool *pgxpool.Pool) *SubscriptionRepoImpl {
	return &SubscriptionRepoImpl{pool: pool}
}

func (sr *SubscriptionRepoImpl) Create(ctx context.Context, sub entity.Subscription) (entity.Subscription, error) {
	sql, args, err := squirrel.Insert(subTable).
		Columns(idCol, serviceNameCol, priceCol, userIdCol, startDateCol, expDateCol).
		Values(sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.ExpirationDate).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return entity.Subscription{}, fmt.Errorf("create query: %w", err)
	}

	_, err = sr.pool.Exec(ctx, sql, args...)
	if err != nil {
		return entity.Subscription{}, fmt.Errorf("exec query: %w", err)
	}

	return sub, nil
}

func (sr *SubscriptionRepoImpl) Get(ctx context.Context, ID uuid.UUID) (entity.Subscription, error) {
	sql, args, err := squirrel.Select(idCol, serviceNameCol, priceCol, userIdCol, startDateCol, expDateCol).
		From(subTable).
		Where(squirrel.Eq{idCol: ID}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return entity.Subscription{}, fmt.Errorf("get query: %w", err)
	}

	var sub entity.Subscription
	err = sr.pool.QueryRow(ctx, sql, args...).
		Scan(&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.ExpirationDate,
		)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Subscription{}, domain.ErrNotFound
		}
		return entity.Subscription{}, fmt.Errorf("get query: %w", err)
	}
	return sub, nil
}

func (sr *SubscriptionRepoImpl) Update(ctx context.Context, sub entity.Subscription) error {
	sql, args, err := squirrel.Update(subTable).
		Set(serviceNameCol, sub.ServiceName).
		Set(priceCol, sub.Price).
		Set(startDateCol, sub.StartDate).
		Set(expDateCol, sub.ExpirationDate).
		Set(updatedAtCol, time.Now()).
		Where(squirrel.Eq{idCol: sub.ID}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("update query: %w", err)
	}

	res, err := sr.pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("update exec: %w", err)
	}

	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (sr *SubscriptionRepoImpl) Delete(ctx context.Context, id uuid.UUID) error {
	sql, args, err := squirrel.Delete(subTable).
		Where(squirrel.Eq{idCol: id}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("delete query: %w", err)
	}

	res, err := sr.pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("delete exec: %w", err)
	}

	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (sr *SubscriptionRepoImpl) List(ctx context.Context, filter domain.SubscriptionFilter) ([]entity.Subscription, error) {
	builder := squirrel.Select(idCol, serviceNameCol, priceCol, userIdCol, startDateCol, expDateCol).
		From(subTable).
		PlaceholderFormat(squirrel.Dollar)

	if filter.UserID != nil {
		builder = builder.Where(squirrel.Eq{userIdCol: *filter.UserID})
	}
	if filter.ServiceName != nil {
		builder = builder.Where(squirrel.Eq{serviceNameCol: *filter.ServiceName})
	}

	sql, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("list query: %w", err)
	}

	rows, err := sr.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list query exec: %w", err)
	}
	defer rows.Close()

	var subs []entity.Subscription
	for rows.Next() {
		var sub entity.Subscription
		err = rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.ExpirationDate,
		)
		if err != nil {
			return nil, fmt.Errorf("list scan: %w", err)
		}
		subs = append(subs, sub)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list rows: %w", err)
	}

	return subs, nil
}

func (sr *SubscriptionRepoImpl) ListByPeriod(ctx context.Context, filter domain.CostFilter) ([]entity.Subscription, error) {
	builder := squirrel.Select(idCol, serviceNameCol, priceCol, userIdCol, startDateCol, expDateCol).
		From(subTable).
		Where(squirrel.LtOrEq{startDateCol: filter.To}).
		Where(squirrel.Or{
			squirrel.Gt{expDateCol: filter.From},
			squirrel.Eq{expDateCol: nil},
		}).
		PlaceholderFormat(squirrel.Dollar)

	if filter.UserID != nil {
		builder = builder.Where(squirrel.Eq{userIdCol: *filter.UserID})
	}
	if filter.ServiceName != nil {
		builder = builder.Where(squirrel.Eq{serviceNameCol: *filter.ServiceName})
	}

	sql, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("list by period query: %w", err)
	}

	rows, err := sr.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list by period exec: %w", err)
	}
	defer rows.Close()

	var subs []entity.Subscription
	for rows.Next() {
		var sub entity.Subscription
		err = rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.ExpirationDate)
		if err != nil {
			return nil, fmt.Errorf("list by period scan: %w", err)
		}
		subs = append(subs, sub)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list by period rows: %w", err)
	}

	return subs, nil
}
