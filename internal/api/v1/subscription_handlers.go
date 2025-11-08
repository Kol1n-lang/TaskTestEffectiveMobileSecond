package v1

import (
	"TaskTestEffectiveMobileSecond/internal/core/entities"
	"TaskTestEffectiveMobileSecond/internal/core/validators"
	"TaskTestEffectiveMobileSecond/internal/services/subscription_service"
	"TaskTestEffectiveMobileSecond/internal/utils"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SubscriptionRouter struct {
	mux     *http.ServeMux
	service subscription_service.SubscriptionServiceInterface
	logger  *zap.Logger
}

func NewSubscriptionRouter(mux *http.ServeMux, service subscription_service.SubscriptionServiceInterface, logger *zap.Logger) *SubscriptionRouter {
	return &SubscriptionRouter{
		mux:     mux,
		service: service,
		logger:  logger,
	}
}

func (subscriptionRouter *SubscriptionRouter) InitHandlers() {
	subscriptionRouter.mux.HandleFunc("/api/v1/subscription/test", subscriptionRouter.testFunc)
	subscriptionRouter.mux.HandleFunc("/api/v1/subscription/create-subscription", subscriptionRouter.postSubscription)
	subscriptionRouter.mux.HandleFunc("/api/v1/subscription/get-subscription", subscriptionRouter.getSubscription)
	subscriptionRouter.mux.HandleFunc("/api/v1/subscription/delete-subscription", subscriptionRouter.deleteSubscription)
	subscriptionRouter.mux.HandleFunc("/api/v1/subscription/update-subscription", subscriptionRouter.updateSubscription)
	subscriptionRouter.mux.HandleFunc("/api/v1/subscription/get-subscriptions-paginated", subscriptionRouter.getSubscriptions)
	subscriptionRouter.mux.HandleFunc("/api/v1/subscription/calc-subscriptions", subscriptionRouter.getSubscriptionsSum)
}

// @Summary Test endpoint
// @Description Simple endpoint to check if service is running
// @Tags subscriptions
// @Accept json
// @Produce json
// @Success 200 {string} string "Service working"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /api/v1/subscription/test [get]
func (subscriptionRouter *SubscriptionRouter) testFunc(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode("Service working"); err != nil {
		utils.WriteError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// @Summary Create a new subscription
// @Description Create a subscription with service name, price, start date and optional end date
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body validators.PostSubscription true "Subscription data"
// @Success 201 {string} string "subscription ID"
// @Failure 400 {object} utils.ErrorResponse
// @Failure 422 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/subscription/create-subscription [post]
func (subscriptionRouter *SubscriptionRouter) postSubscription(w http.ResponseWriter, r *http.Request) {
	subscriptionRouter.logger.Debug("POST /create-subscription called")

	subscription := new(validators.PostSubscription)
	if err := json.NewDecoder(r.Body).Decode(subscription); err != nil {
		subscriptionRouter.logger.Warn("Invalid request body", zap.Error(err))
		utils.WriteError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := subscription.Validate(); err != nil {
		subscriptionRouter.logger.Warn("Validation failed", zap.Error(err))
		utils.WriteError(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	res, err := subscriptionRouter.service.PostSubscription(subscription)
	if err != nil {
		subscriptionRouter.logger.Error("Service error", zap.Error(err))
		utils.WriteError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(res); err != nil {
		subscriptionRouter.logger.Error("Failed to encode response", zap.Error(err))
		utils.WriteError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	subscriptionRouter.logger.Info("POST /create-subscription succeeded", zap.String("subscription_id", res))
}

// @Summary Delete a subscription by ID
// @Description Delete a subscription using its UUID. Returns 204 No Content on success.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription_id query string true "Subscription UUID"
// @Success 204 "No Content"
// @Failure 400 {object} utils.ErrorResponse "Invalid subscription ID"
// @Failure 422 {object} utils.ErrorResponse "Invalid UUID format"
// @Failure 404 {object} utils.ErrorResponse "Subscription not found"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /api/v1/subscription/delete-subscription [delete]
func (subscriptionRouter *SubscriptionRouter) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	subscriptionRouter.logger.Debug("DELETE /subscription called")

	subscriptionID := r.URL.Query().Get("subscription_id")
	if err := uuid.Validate(subscriptionID); err != nil {
		subscriptionRouter.logger.Warn("Invalid subscription_id", zap.String("subscription_id", subscriptionID), zap.Error(err))
		utils.WriteError(w, "invalid subscription id", http.StatusUnprocessableEntity)
		return
	}

	err := subscriptionRouter.service.DeleteSubscription(subscriptionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			subscriptionRouter.logger.Warn("Subscription not found", zap.String("subscription_id", subscriptionID))
			utils.WriteError(w, "subscription not found", http.StatusNotFound)
			return
		}

		subscriptionRouter.logger.Error("Internal error while deleting subscription", zap.String("subscription_id", subscriptionID), zap.Error(err))
		utils.WriteError(w, "failed to delete subscription", http.StatusInternalServerError)
		return
	}

	subscriptionRouter.logger.Info("Subscription deleted", zap.String("subscription_id", subscriptionID))
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Get subscription by ID
// @Description Retrieve a subscription using its UUID. Returns full subscription details.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription_id query string true "Subscription UUID"
// @Success 200 {object} entities.Subscription "Subscription details"
// @Failure 400 {object} utils.ErrorResponse "Invalid subscription ID"
// @Failure 422 {object} utils.ErrorResponse "Invalid UUID format"
// @Failure 404 {object} utils.ErrorResponse "Subscription not found"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /api/v1/subscription/get-subscription [get]
func (subscriptionRouter *SubscriptionRouter) getSubscription(w http.ResponseWriter, r *http.Request) {
	subscriptionRouter.logger.Debug("GET /subscription called")

	subscriptionID := r.URL.Query().Get("subscription_id")
	if err := uuid.Validate(subscriptionID); err != nil {
		subscriptionRouter.logger.Warn("Invalid subscription_id", zap.String("subscription_id", subscriptionID), zap.Error(err))
		utils.WriteError(w, "invalid subscription id", http.StatusUnprocessableEntity)
		return
	}

	sub, err := subscriptionRouter.service.GetSubscription(subscriptionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			subscriptionRouter.logger.Warn("Subscription not found", zap.String("subscription_id", subscriptionID))
			utils.WriteError(w, "subscription not found", http.StatusNotFound)
			return
		}
		subscriptionRouter.logger.Error("Internal error while fetching subscription", zap.Error(err))
		utils.WriteError(w, "failed to fetch subscription", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(sub); err != nil {
		subscriptionRouter.logger.Error("Failed to encode response", zap.Error(err))
		utils.WriteError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	subscriptionRouter.logger.Info("GET /subscription succeeded", zap.String("subscription_id", sub.ID))
}

// @Summary Update a subscription
// @Description Update subscription fields like service name, price, start date, and end date
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body validators.PutSubscription true "Subscription data"
// @Success 200 {object} entities.Subscription "Updated subscription"
// @Failure 400 {object} utils.ErrorResponse "Invalid request body"
// @Failure 422 {object} utils.ErrorResponse "Validation error / invalid date format"
// @Failure 404 {object} utils.ErrorResponse "Subscription not found"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /api/v1/subscription/update-subscription [put]
func (subscriptionRouter *SubscriptionRouter) updateSubscription(w http.ResponseWriter, r *http.Request) {
	var putSubscription validators.PutSubscription
	if err := json.NewDecoder(r.Body).Decode(&putSubscription); err != nil {
		subscriptionRouter.logger.Warn("Invalid request body", zap.Error(err))
		utils.WriteError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := putSubscription.Validate(); err != nil {
		subscriptionRouter.logger.Warn("Validation failed", zap.Error(err))
		utils.WriteError(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	updated, err := subscriptionRouter.service.PutSubscription(&putSubscription)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, "subscription not found", http.StatusNotFound)
			return
		} else if errors.Is(err, utils.ErrInvalidStartDate) ||
			errors.Is(err, utils.ErrInvalidEndDate) {
			utils.WriteError(w, "error in date format, expected MM-YYYY", http.StatusUnprocessableEntity)
			return
		}
		utils.WriteError(w, "failed to update subscription", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(updated); err != nil {
		utils.WriteError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// @Summary Get paginated subscriptions
// @Description Retrieve subscriptions with pagination. Query params: page (default 1), size (default 10)
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Success 200 {array} entities.Subscription "Paginated subscriptions"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /api/v1/subscription/get-subscriptions-paginated [get]
func (subscriptionRouter *SubscriptionRouter) getSubscriptions(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	sizeStr := r.URL.Query().Get("size")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	size, err := strconv.Atoi(sizeStr)
	if err != nil || size <= 0 {
		size = 10
	}

	subscriptions, err := subscriptionRouter.service.GetSubscriptionsPaginated(page, size)
	if err != nil {
		http.Error(w, "Failed to fetch subscriptions", http.StatusInternalServerError)
		return
	}
	if subscriptions == nil {
		subscriptions = []entities.Subscription{}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(subscriptions); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// @Summary Calculate subscriptions sum
// @Description Calculate total subscription costs for a given period with optional filtering. Returns detailed breakdown and total sum.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param start_date query string true "Start period in MM-YYYY format"
// @Param end_date query string false "End period in MM-YYYY format (defaults to start_date if omitted)"
// @Param user_id query string false "Filter by user ID"
// @Param service_name query string false "Filter by service name"
// @Success 200 {object} map[string]interface{} "Subscription calculation results"
// @Success 200 {object} entities.SubscriptionsSumResponse "Subscription calculation results"
// @Failure 400 {object} utils.ErrorResponse "Invalid date format, missing start_date, or end_date before start_date"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /api/v1/subscription/calc-subscriptions [get]
func (subscriptionRouter *SubscriptionRouter) getSubscriptionsSum(w http.ResponseWriter, r *http.Request) {
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")

	if startDateStr == "" {
		http.Error(w, "start_date and end_date are required", http.StatusBadRequest)
		return
	} else if endDateStr == "" {
		endDateStr = startDateStr
	}

	startDate, err := time.Parse("01-2006", startDateStr)
	if err != nil {
		http.Error(w, "invalid start_date format, expected MM-YYYY", http.StatusBadRequest)
		return
	}
	endDate, err := time.Parse("01-2006", endDateStr)
	if err != nil {
		http.Error(w, "invalid end_date format, expected MM-YYYY", http.StatusBadRequest)
		return
	}
	if endDate.Before(startDate) {
		http.Error(w, "end_date cannot be before start_date", http.StatusBadRequest)
		return
	}

	results, totalSum, err := subscriptionRouter.service.GetSubscriptionsSum(&startDate, &endDate, userID, serviceName)
	if err != nil {
		http.Error(w, "failed to calculate subscriptions sum", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"results":   results,
		"total_sum": totalSum,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
