package subscription_repo

import (
	"TaskTestEffectiveMobileSecond/internal/core/entities"
	"TaskTestEffectiveMobileSecond/internal/core/validators"
	"time"
)

type SubscriptionRepoInterface interface {
	InsertSubscription(serviceName string, price int, userID string, startDate string, endDate *string) (string, error)
	DeleteSubscriptionByUUID(subscriptionUUID string) error
	GetSubscriptionByUUID(subscriptionUUID string) (*entities.Subscription, error)
	UpdateSubscription(subscription *validators.PutSubscription) (*entities.Subscription, error)
	GetSubscriptions(limit, offset int) ([]entities.Subscription, error)
	GetSubscriptionsSum(startDate, endDate *time.Time, userID, serviceName string) ([]entities.SubscriptionSumResult, error)
}
