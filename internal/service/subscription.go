package service

import (
	"context"
	"effective-mobile/internal/domain"
	"effective-mobile/internal/repository"
	"effective-mobile/internal/service/dto"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type subscriptionService struct {
	repo   repository.SubscriptionRepository
	logger zerolog.Logger
}

func NewSubscriptionService(repo repository.SubscriptionRepository, logger zerolog.Logger) SubscriptionService {
	return &subscriptionService{
		repo:   repo,
		logger: logger.With().Str("component", "subscription_service").Logger(),
	}
}

func (s *subscriptionService) Create(ctx context.Context, req *dto.CreateSubscriptionRequest) (*domain.Subscription, error) {
	s.logger.Info().
		Str("service_name", req.ServiceName).
		Str("user_id", req.UserID).
		Msg("Creating subscription")
	s.logger.Info().Str("raw_user_id", req.UserID).Msg("Got user_id")

	userID, err := uuid.Parse(req.UserID)
	if err != nil {

		return nil, domain.ErrInvalidUserID
	}

	startDate, err := parseMonthDate(req.StartDate)
	if err != nil {
		return nil, domain.ErrInvalidDateFormat
	}

	subscription := &domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
	}

	if req.EndDate != nil && *req.EndDate != "" {
		endDate, err := parseMonthDate(*req.EndDate)
		if err != nil {
			return nil, domain.ErrInvalidDateFormat
		}
		subscription.EndDate = &endDate
	}

	if err := subscription.Validate(); err != nil {
		s.logger.Error().Err(err).Msg("Subscription validation failed")
		return nil, err
	}

	if err := s.repo.Create(ctx, subscription); err != nil {
		s.logger.Error().Err(err).Msg("Failed to create subscription")
		return nil, err
	}

	s.logger.Info().Str("id", subscription.ID.String()).Msg("Subscription created successfully")
	return subscription, nil
}

func (s *subscriptionService) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, domain.ErrInvalidUserID
	}

	subscription, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error().Err(err).Str("id", id).Msg("Failed to get subscription")
		return nil, err
	}

	return subscription, nil
}

func (s *subscriptionService) List(ctx context.Context, req *dto.ListSubscriptionsRequest) ([]*domain.Subscription, error) {
	options := domain.ListOptions{
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	if req.UserID != "" {
		userID, err := uuid.Parse(req.UserID)
		if err != nil {
			return nil, domain.ErrInvalidUserID
		}
		options.UserID = &userID
	}

	if req.ServiceName != "" {
		options.ServiceName = &req.ServiceName
	}

	subscriptions, err := s.repo.List(ctx, options)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to list subscriptions")
		return nil, err
	}

	s.logger.Debug().Int("count", len(subscriptions)).Msg("Listed subscriptions")
	return subscriptions, nil
}

func (s *subscriptionService) Update(ctx context.Context, id string, req *dto.UpdateSubscriptionRequest) (*domain.Subscription, error) {
	subscription, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.ServiceName != nil {
		subscription.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		subscription.Price = *req.Price
	}
	if req.UserID != nil {
		userID, err := uuid.Parse(*req.UserID)
		if err != nil {
			return nil, domain.ErrInvalidUserID
		}
		subscription.UserID = userID
	}
	if req.StartDate != nil {
		startDate, err := parseMonthDate(*req.StartDate)
		if err != nil {
			return nil, domain.ErrInvalidDateFormat
		}
		subscription.StartDate = startDate
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			subscription.EndDate = nil
		} else {
			endDate, err := parseMonthDate(*req.EndDate)
			if err != nil {
				return nil, domain.ErrInvalidDateFormat
			}
			subscription.EndDate = &endDate
		}
	}

	if err := subscription.Validate(); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, subscription); err != nil {
		s.logger.Error().Err(err).Str("id", id).Msg("Failed to update subscription")
		return nil, err
	}

	s.logger.Info().Str("id", id).Msg("Subscription updated successfully")
	return subscription, nil
}

func (s *subscriptionService) Delete(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return domain.ErrInvalidUserID
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error().Err(err).Str("id", id).Msg("Failed to delete subscription")
		return err
	}

	s.logger.Info().Str("id", id).Msg("Subscription deleted successfully")
	return nil
}

func (s *subscriptionService) GetSummary(ctx context.Context, req *dto.SummaryRequest) (*domain.Summary, error) {
	startDate, err := parseMonthDate(req.Start)
	if err != nil {
		return nil, domain.ErrInvalidDateFormat
	}

	endDate, err := parseMonthDate(req.End)
	if err != nil {
		return nil, domain.ErrInvalidDateFormat
	}

	options := domain.SummaryOptions{
		StartDate: startDate,
		EndDate:   endDate,
	}

	if req.UserID != "" {
		userID, err := uuid.Parse(req.UserID)
		if err != nil {
			return nil, domain.ErrInvalidUserID
		}
		options.UserID = &userID
	}

	if req.ServiceName != "" {
		serviceName, err := url.QueryUnescape(req.ServiceName)
		if err != nil {
			return nil, domain.ErrInvalidServiceName
		}
		options.ServiceName = &serviceName
	}

	if options.ServiceName != nil {
		s.logger.Debug().Str("service_name", *options.ServiceName).Msg("Parsed service name")
	} else {
		s.logger.Debug().Msg("No service name provided")
	}

	total, err := s.repo.GetSummary(ctx, options)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to calculate summary")
		return nil, err
	}

	summary := &domain.Summary{
		Total:    total,
		Currency: "RUB",
		Period: domain.Period{
			Start: startDate,
			End:   endDate,
		},
	}

	s.logger.Debug().Int64("total", total).Msg("Summary calculated")
	return summary, nil
}

func parseMonthDate(dateStr string) (time.Time, error) {
	if len(dateStr) != 7 || dateStr[2] != '-' {
		return time.Time{}, fmt.Errorf("invalid date format, expected MM-YYYY")
	}

	date, err := time.Parse("01-2006", dateStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date format, expected MM-YYYY")
	}

	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}
