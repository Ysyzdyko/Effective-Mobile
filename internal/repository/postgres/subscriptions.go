package postgres

import (
	"context"
	"database/sql"
	"effective-mobile/internal/domain"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
)

type subscriptionRepository struct {
	db     *sqlx.DB
	logger zerolog.Logger
}

func NewSubscriptionRepository(db *sqlx.DB, logger zerolog.Logger) *subscriptionRepository {
	return &subscriptionRepository{
		db:     db,
		logger: logger.With().Str("component", "subscription_repository").Logger(),
	}
}

func (r *subscriptionRepository) Create(ctx context.Context, subscription *domain.Subscription) error {
	subscription.ID = uuid.New()
	subscription.CreatedAt = time.Now()
	subscription.UpdatedAt = time.Now()

	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.ExecContext(ctx, query,
		subscription.ID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		subscription.CreatedAt,
		subscription.UpdatedAt,
	)

	if err != nil {
		r.logger.Error().Err(err).Msg("Failed to create subscription")
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	r.logger.Debug().Str("id", subscription.ID.String()).Msg("Subscription created")
	return nil
}

func (r *subscriptionRepository) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	var subscription domain.Subscription

	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1`

	err := r.db.GetContext(ctx, &subscription, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrSubscriptionNotFound
		}
		r.logger.Error().Err(err).Str("id", id).Msg("Failed to get subscription")
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &subscription, nil
}

func (r *subscriptionRepository) List(ctx context.Context, options domain.ListOptions) ([]*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE ($1::uuid IS NULL OR user_id = $1)
		  AND ($2::text IS NULL OR service_name ILIKE '%' || $2 || '%')
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`

	var subscriptions []*domain.Subscription
	err := r.db.SelectContext(ctx, &subscriptions, query,
		options.UserID,
		options.ServiceName,
		options.Limit,
		options.Offset,
	)

	if err != nil {
		r.logger.Error().Err(err).Msg("Failed to list subscriptions")
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) Update(ctx context.Context, subscription *domain.Subscription) error {
	subscription.UpdatedAt = time.Now()

	query := `
		UPDATE subscriptions 
		SET service_name = $2, price = $3, user_id = $4, start_date = $5, end_date = $6, updated_at = $7
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query,
		subscription.ID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		subscription.UpdatedAt,
	)

	if err != nil {
		r.logger.Error().Err(err).Str("id", subscription.ID.String()).Msg("Failed to update subscription")
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrSubscriptionNotFound
	}

	r.logger.Debug().Str("id", subscription.ID.String()).Msg("Subscription updated")
	return nil
}

func (r *subscriptionRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Error().Err(err).Str("id", id).Msg("Failed to delete subscription")
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrSubscriptionNotFound
	}

	r.logger.Debug().Str("id", id).Msg("Subscription deleted")
	return nil
}

func (r *subscriptionRepository) GetSummary(ctx context.Context, options domain.SummaryOptions) (int64, error) {
	query := `
		WITH date_series AS (
			SELECT generate_series(
				date_trunc('month', $1::date),
				date_trunc('month', $2::date),
				'1 month'::interval
			)::date AS month
		),
		active_subscriptions AS (
			SELECT s.price, ds.month
			FROM subscriptions s
			CROSS JOIN date_series ds
			WHERE s.start_date <= ds.month + interval '1 month - 1 day'
			  AND (s.end_date IS NULL OR s.end_date >= ds.month)
			  AND ($3::uuid IS NULL OR s.user_id = $3)
			  AND ($4::text IS NULL OR REPLACE(s.service_name, '+', ' ') ILIKE '%' || REPLACE($4, '+', ' ') || '%')
		)
		SELECT COALESCE(SUM(price), 0) FROM active_subscriptions`

	var total int64
	err := r.db.GetContext(ctx, &total, query,
		options.StartDate,
		options.EndDate,
		options.UserID,
		options.ServiceName,
	)

	if err != nil {
		r.logger.Error().Err(err).Msg("Failed to calculate summary")
		return 0, fmt.Errorf("failed to calculate summary: %w", err)
	}

	return total, nil
}
