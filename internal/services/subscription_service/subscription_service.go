package subscription_service

import (
	"TaskTestEffectiveMobileSecond/internal/core/entities"
	"TaskTestEffectiveMobileSecond/internal/core/validators"
	"TaskTestEffectiveMobileSecond/internal/repositories/subscription_repo"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
)

type SubscriptionServiceInterface interface {
	PostSubscription(subscription *validators.PostSubscription) (string, error)
	DeleteSubscription(subscriptionUUID string) error
	GetSubscription(subscriptionUUID string) (*entities.Subscription, error)
	PutSubscription(subscription *validators.PutSubscription) (*entities.Subscription, error)
	GetSubscriptionsPaginated(page, size int) ([]entities.Subscription, error)
	GetSubscriptionsSum(startDate, endDate *time.Time, userID, serviceName string) ([]entities.SubscriptionSumResult, int, error)
}

type SubscriptionService struct {
	repo   subscription_repo.SubscriptionRepoInterface
	logger *zap.Logger
}

func NewSubscriptionService(repo subscription_repo.SubscriptionRepoInterface, logger *zap.Logger) SubscriptionServiceInterface {
	return &SubscriptionService{repo: repo, logger: logger}
}

func (service *SubscriptionService) PostSubscription(subscription *validators.PostSubscription) (string, error) {
	service.logger.Debug("PostSubscription called", zap.String("serviceName", subscription.ServiceName))

	res, err := service.repo.InsertSubscription(
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		&subscription.EndDate,
	)
	if err != nil {
		service.logger.Error("Failed to create subscription", zap.Error(err))
		return "", err
	}

	service.logger.Info("Subscription successfully created", zap.String("subscription_id", res))
	return res, nil
}

func (service *SubscriptionService) DeleteSubscription(subscriptionUUID string) error {
	service.logger.Debug("DeleteSubscription called", zap.String("subscription_id", subscriptionUUID))

	err := service.repo.DeleteSubscriptionByUUID(subscriptionUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			service.logger.Warn("Subscription not found", zap.String("subscription_id", subscriptionUUID))
			return sql.ErrNoRows
		}

		service.logger.Error("Repository error while deleting subscription", zap.String("subscription_id", subscriptionUUID), zap.Error(err))
		return fmt.Errorf("internal server error")
	}

	service.logger.Info("Subscription deleted successfully", zap.String("subscription_id", subscriptionUUID))
	return nil
}

func (service *SubscriptionService) GetSubscription(subscriptionUUID string) (*entities.Subscription, error) {
	service.logger.Debug("GetSubscription called", zap.String("subscription_id", subscriptionUUID))

	sub, err := service.repo.GetSubscriptionByUUID(subscriptionUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			service.logger.Warn("Subscription not found", zap.String("subscription_id", subscriptionUUID))
			return nil, sql.ErrNoRows
		}
		service.logger.Error("Repository error while fetching subscription", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	service.logger.Info("Subscription fetched", zap.String("subscription_id", subscriptionUUID))
	return sub, nil
}

func (service *SubscriptionService) PutSubscription(req *validators.PutSubscription) (*entities.Subscription, error) {
	service.logger.Debug("PutSubscription called", zap.String("subscription_id", req.ID))

	sub, err := service.repo.UpdateSubscription(req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	service.logger.Info("PutSubscription succeeded", zap.String("subscription_id", sub.ID))
	return sub, nil
}

func (service *SubscriptionService) GetSubscriptionsPaginated(page, size int) ([]entities.Subscription, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}

	offset := (page - 1) * size
	service.logger.Debug("Fetching paginated subscriptions",
		zap.Int("page", page),
		zap.Int("size", size),
		zap.Int("offset", offset),
	)

	subscriptions, err := service.repo.GetSubscriptions(size, offset)
	if err != nil {
		service.logger.Error("Failed to fetch subscriptions", zap.Error(err))
		return nil, err
	}

	service.logger.Info("Paginated subscriptions fetched successfully",
		zap.Int("count", len(subscriptions)),
	)
	return subscriptions, nil
}

func (service *SubscriptionService) GetSubscriptionsSum(startDate, endDate *time.Time, userID, serviceName string) ([]entities.SubscriptionSumResult, int, error) {
	service.logger.Debug("Calculating subscriptions sum",
		zap.String("user_id", userID),
		zap.String("service_name", serviceName),
		zap.Any("start_date", startDate),
		zap.Any("end_date", endDate),
	)

	results, err := service.repo.GetSubscriptionsSum(startDate, endDate, userID, serviceName)
	if err != nil {
		service.logger.Error("Failed to calculate subscriptions sum", zap.Error(err))
		return nil, 0, err
	}

	totalSum := 0
	for _, result := range results {
		totalSum += result.TotalSum
	}

	service.logger.Info("Subscriptions sum calculated successfully",
		zap.Int("count", len(results)),
		zap.Int("total_sum", totalSum),
	)

	return results, totalSum, nil
}
