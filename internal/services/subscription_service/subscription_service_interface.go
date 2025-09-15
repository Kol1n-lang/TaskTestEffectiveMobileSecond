package subscription_service

import (
	"TaskTestEffectiveMobileSecond/internal/core/entities"
	"TaskTestEffectiveMobileSecond/internal/core/validators"
	"time"
)

type SubscriptionServiceInterface interface {
	PostSubscription(subscription *validators.PostSubscription) (string, error)
	DeleteSubscription(subscriptionUUID string) error
	GetSubscription(subscriptionUUID string) (*entities.Subscription, error)
	PutSubscription(subscription *validators.PutSubscription) (*entities.Subscription, error)
	GetSubscriptionsPaginated(page, size int) ([]entities.Subscription, error)
	GetSubscriptionsSum(startDate, endDate *time.Time, userID, serviceName string) ([]entities.SubscriptionSumResult, error)
}
