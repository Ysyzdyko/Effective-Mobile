package repository

import (
	"context"
	"effective-mobile/internal/domain"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *domain.Subscription) error
	GetByID(ctx context.Context, id string) (*domain.Subscription, error)
	List(ctx context.Context, options domain.ListOptions) ([]*domain.Subscription, error)
	Update(ctx context.Context, subscription *domain.Subscription) error
	Delete(ctx context.Context, id string) error
	GetSummary(ctx context.Context, options domain.SummaryOptions) (int64, error)
}
