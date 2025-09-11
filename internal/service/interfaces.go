package service

import (
	"context"
	"effective-mobile/internal/domain"
	"effective-mobile/internal/service/dto"
)

type SubscriptionService interface {
	Create(ctx context.Context, req *dto.CreateSubscriptionRequest) (*domain.Subscription, error)
	GetByID(ctx context.Context, id string) (*domain.Subscription, error)
	List(ctx context.Context, req *dto.ListSubscriptionsRequest) ([]*domain.Subscription, error)
	Update(ctx context.Context, id string, req *dto.UpdateSubscriptionRequest) (*domain.Subscription, error)
	Delete(ctx context.Context, id string) error
	GetSummary(ctx context.Context, req *dto.SummaryRequest) (*domain.Summary, error)
}
