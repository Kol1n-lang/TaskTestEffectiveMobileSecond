package subscription_repo

import (
	"TaskTestEffectiveMobileSecond/internal/core/entities"
	"TaskTestEffectiveMobileSecond/internal/core/validators"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"go.uber.org/zap"
)

type SubscriptionRepoInterface interface {
	InsertSubscription(serviceName string, price int, userID string, startDate string, endDate *string) (string, error)
	DeleteSubscriptionByUUID(subscriptionUUID string) error
	GetSubscriptionByUUID(subscriptionUUID string) (*entities.Subscription, error)
	UpdateSubscription(subscription *validators.PutSubscription) (*entities.Subscription, error)
	GetSubscriptions(limit, offset int) ([]entities.Subscription, error)
	GetSubscriptionsSum(startDate, endDate *time.Time, userID, serviceName string) ([]entities.SubscriptionSumResult, error)
}

type SubscriptionRepo struct {
	db     *sql.DB
	logger *zap.Logger
}

func NewSubscriptionRepo(db *sql.DB, logger *zap.Logger) SubscriptionRepoInterface {
	return &SubscriptionRepo{db: db, logger: logger}
}

func (repo *SubscriptionRepo) InsertSubscription(serviceName string, price int, userID string, startDate string, endDate *string) (string, error) {
	var serviceID string

	repo.logger.Debug("InsertSubscription called",
		zap.String("service", serviceName),
		zap.Int("price", price),
		zap.String("user_id", userID),
	)

	err := squirrel.Insert("services").
		Columns("name").
		Values(serviceName).
		PlaceholderFormat(squirrel.Dollar).
		Suffix("ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id").
		RunWith(repo.db).
		QueryRow().
		Scan(&serviceID)

	if err != nil {
		repo.logger.Error("Failed to upsert service", zap.Error(err))
		return "", err
	}

	startDateParse, err := time.Parse("01-2006", startDate)
	if err != nil {
		repo.logger.Error("Invalid startDate format", zap.Error(err))
		return "", err
	}

	var endDateParse *time.Time
	if endDate != nil && *endDate != "" {
		parseDate, err := time.Parse("01-2006", *endDate)
		if err != nil {
			repo.logger.Error("Invalid endDate format", zap.Error(err))
			return "", err
		}
		endDateParse = &parseDate
		if endDateParse.Before(startDateParse) {
			return "", errors.New("endDate cannot be before startDate")
		}
	} else {
		endDateParse = &startDateParse
	}

	var subscriptionID string
	err = squirrel.Insert("subscriptions").
		Columns("service_id", "price", "user_id", "start_date", "end_date").
		Values(serviceID, price, userID, startDateParse, endDateParse).
		PlaceholderFormat(squirrel.Dollar).
		Suffix("RETURNING id").
		RunWith(repo.db).
		QueryRow().
		Scan(&subscriptionID)

	if err != nil {
		repo.logger.Error("Failed to insert subscription", zap.Error(err))
		return "", err
	}

	repo.logger.Info("Subscription created",
		zap.String("subscription_id", subscriptionID),
		zap.String("service_id", serviceID),
	)
	return subscriptionID, nil
}

func (repo *SubscriptionRepo) DeleteSubscriptionByUUID(subscriptionUUID string) error {
	repo.logger.Debug("Deleting subscription from DB", zap.String("subscription_id", subscriptionUUID))

	deleteQuery := squirrel.Delete("subscriptions").
		Where(squirrel.Eq{"id": subscriptionUUID}).
		PlaceholderFormat(squirrel.Dollar)

	sqlQuery, args, _ := deleteQuery.ToSql()
	repo.logger.Debug("Generated DELETE query",
		zap.String("sql", sqlQuery),
		zap.Any("args", args))

	result, err := deleteQuery.RunWith(repo.db).Exec()
	if err != nil {
		repo.logger.Error("Failed to execute DELETE",
			zap.String("subscription_id", subscriptionUUID),
			zap.Error(err))
		return fmt.Errorf("internal server error")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		repo.logger.Error("Failed to get rows affected", zap.Error(err))
		return fmt.Errorf("internal server error")
	}

	if rowsAffected == 0 {
		repo.logger.Warn("Subscription not found in DB",
			zap.String("subscription_id", subscriptionUUID))
		return sql.ErrNoRows
	}

	repo.logger.Info("Subscription deleted from DB",
		zap.String("subscription_id", subscriptionUUID),
		zap.Int64("rows_affected", rowsAffected))
	return nil
}

func (repo *SubscriptionRepo) GetSubscriptionByUUID(subscriptionUUID string) (*entities.Subscription, error) {
	repo.logger.Debug("Fetching subscription from DB", zap.String("subscription_id", subscriptionUUID))

	var subscription entities.Subscription

	query := squirrel.StatementBuilder.
		Select(
			"s.id",
			"sv.name",
			"s.price",
			"s.user_id",
			"s.start_date",
			"s.end_date",
			"s.created_at",
			"s.updated_at",
		).
		From("subscriptions s").
		Join("services sv ON s.service_id = sv.id").
		Where(squirrel.Eq{"s.id": subscriptionUUID}).
		PlaceholderFormat(squirrel.Dollar)

	sqlQuery, args, _ := query.ToSql()
	repo.logger.Debug("Generated SELECT query",
		zap.String("sql", sqlQuery),
		zap.Any("args", args))

	err := query.RunWith(repo.db).QueryRow().Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			repo.logger.Warn("Subscription not found", zap.String("subscription_id", subscriptionUUID))
			return nil, sql.ErrNoRows
		}
		repo.logger.Error("Failed to fetch subscription", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	repo.logger.Info("Subscription fetched successfully", zap.String("subscription_id", subscriptionUUID))
	return &subscription, nil
}

func (repo *SubscriptionRepo) UpdateSubscription(subscription *validators.PutSubscription) (*entities.Subscription, error) {
	repo.logger.Debug("Updating subscription", zap.String("subscription_id", subscription.ID))

	var serviceID string
	var err error

	if subscription.ServiceName != nil {
		err = squirrel.Insert("services").
			Columns("name").
			Values(*subscription.ServiceName).
			PlaceholderFormat(squirrel.Dollar).
			Suffix("ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id").
			RunWith(repo.db).
			QueryRow().
			Scan(&serviceID)
	} else {
		err = squirrel.Select("service_id").
			From("subscriptions").
			Where(squirrel.Eq{"id": subscription.ID}).
			PlaceholderFormat(squirrel.Dollar).
			RunWith(repo.db).
			QueryRow().
			Scan(&serviceID)
	}

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			repo.logger.Warn("Subscription not found", zap.String("subscription_id", subscription.ID))
			return nil, sql.ErrNoRows
		}
		repo.logger.Error("Failed to get service_id", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	var parsedStartDate, parsedEndDate interface{}

	if subscription.StartDate != nil {
		startDate, err := time.Parse("01-2006", *subscription.StartDate)
		if err != nil {
			return nil, fmt.Errorf("invalid start_date format, expected MM-YYYY")
		}
		parsedStartDate = startDate
	} else {
		parsedStartDate = nil
	}

	if subscription.EndDate != nil {
		endDate, err := time.Parse("01-2006", *subscription.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end_date format, expected MM-YYYY")
		}
		parsedEndDate = endDate
	} else {
		parsedEndDate = nil
	}

	updateBuilder := squirrel.Update("subscriptions").
		Set("service_id", serviceID).
		Set("updated_at", squirrel.Expr("now()")).
		Where(squirrel.Eq{"id": subscription.ID}).
		PlaceholderFormat(squirrel.Dollar)

	if subscription.Price != nil {
		updateBuilder = updateBuilder.Set("price", *subscription.Price)
	}
	if parsedStartDate != nil {
		updateBuilder = updateBuilder.Set("start_date", parsedStartDate)
	}
	if parsedEndDate != nil {
		updateBuilder = updateBuilder.Set("end_date", parsedEndDate)
	}

	var updated entities.Subscription

	returningQuery := squirrel.Select(
		"s.id",
		"sv.name",
		"s.price",
		"s.user_id",
		"s.start_date",
		"s.end_date",
		"s.created_at",
		"s.updated_at",
	).
		From("subscriptions s").
		Join("services sv ON s.service_id = sv.id").
		Where(squirrel.Eq{"s.id": subscription.ID}).
		PlaceholderFormat(squirrel.Dollar)

	tx, err := repo.db.Begin()
	if err != nil {
		repo.logger.Error("Failed to begin transaction", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}
	defer tx.Rollback()

	_, err = updateBuilder.RunWith(tx).Exec()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			repo.logger.Warn("Subscription not found for update", zap.String("subscription_id", subscription.ID))
			return nil, sql.ErrNoRows
		}
		repo.logger.Error("Failed to update subscription", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	err = returningQuery.RunWith(tx).QueryRow().Scan(
		&updated.ID,
		&updated.ServiceName,
		&updated.Price,
		&updated.UserID,
		&updated.StartDate,
		&updated.EndDate,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if err != nil {
		repo.logger.Error("Failed to fetch updated subscription", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	if err = tx.Commit(); err != nil {
		repo.logger.Error("Failed to commit transaction", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	repo.logger.Info("Subscription updated", zap.String("subscription_id", updated.ID))
	return &updated, nil
}

func (repo *SubscriptionRepo) GetSubscriptions(limit, offset int) ([]entities.Subscription, error) {
	repo.logger.Debug("Fetching subscriptions list",
		zap.Int("limit", limit),
		zap.Int("offset", offset),
	)

	query := squirrel.Select(
		"s.id",
		"sv.name",
		"s.price",
		"s.user_id",
		"s.start_date",
		"s.end_date",
		"s.created_at",
		"s.updated_at",
	).
		From("subscriptions s").
		Join("services sv ON s.service_id = sv.id").
		OrderBy("s.created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		PlaceholderFormat(squirrel.Dollar)

	rows, err := query.RunWith(repo.db).Query()
	if err != nil {
		repo.logger.Error("Failed to fetch subscriptions list", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}
	defer func() {
		if err := rows.Close(); err != nil {
			repo.logger.Warn("Failed to close rows", zap.Error(err))
		}
	}()

	var subscriptions []entities.Subscription
	for rows.Next() {
		var subscription entities.Subscription
		err := rows.Scan(
			&subscription.ID,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserID,
			&subscription.StartDate,
			&subscription.EndDate,
			&subscription.CreatedAt,
			&subscription.UpdatedAt,
		)
		if err != nil {
			repo.logger.Error("Failed to scan subscription row", zap.Error(err))
			return nil, fmt.Errorf("internal server error")
		}
		subscriptions = append(subscriptions, subscription)
	}

	if err = rows.Err(); err != nil {
		repo.logger.Error("Row iteration error", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	repo.logger.Info("Subscriptions fetched successfully", zap.Int("count", len(subscriptions)))
	return subscriptions, nil
}

func (repo *SubscriptionRepo) GetSubscriptionsSum(startDate, endDate *time.Time, userID, serviceName string) ([]entities.SubscriptionSumResult, error) {
	repo.logger.Debug("Calculating subscriptions sum in Postgres",
		zap.Timep("start_date", startDate),
		zap.Timep("end_date", endDate),
		zap.String("user_id", userID),
		zap.String("service_name", serviceName),
	)

	query := squirrel.Select(
		"subscriptions.user_id",
		"services.name",
		`SUM(
                subscriptions.price * (
                    EXTRACT(YEAR FROM age(LEAST(subscriptions.end_date, $1), GREATEST(subscriptions.start_date, $2))) * 12 +
                    EXTRACT(MONTH FROM age(LEAST(subscriptions.end_date, $1), GREATEST(subscriptions.start_date, $2))) + 1
                )
            ) AS total_sum`,
	).
		From("subscriptions").
		Join("services ON subscriptions.service_id = services.id").
		Where(squirrel.Expr("subscriptions.start_date <= ?", endDate)).
		Where(squirrel.Expr("subscriptions.end_date >= ?", startDate)).
		GroupBy("subscriptions.user_id", "services.name").
		PlaceholderFormat(squirrel.Dollar)

	if userID != "" {
		query = query.Where(squirrel.Eq{"subscriptions.user_id": userID})
	}
	if serviceName != "" {
		query = query.Where(squirrel.Eq{"services.name": serviceName})
	}

	// Получаем SQL и аргументы
	sqlQuery, args, err := query.ToSql()
	if err != nil {
		repo.logger.Error("Failed to build query", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	repo.logger.Debug("Generated SQL query", zap.String("sql", sqlQuery), zap.Any("args", args))

	rows, err := repo.db.Query(sqlQuery, args...)
	if err != nil {
		repo.logger.Error("Failed to execute sum query", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}
	defer func() {
		if err := rows.Close(); err != nil {
			repo.logger.Warn("Failed to close rows", zap.Error(err))
		}
	}()

	var results []entities.SubscriptionSumResult
	for rows.Next() {
		var result entities.SubscriptionSumResult
		var svc string

		if err := rows.Scan(&result.UserID, &svc, &result.TotalSum); err != nil {
			repo.logger.Error("Failed to scan sum result", zap.Error(err))
			return nil, fmt.Errorf("internal server error")
		}

		result.ServiceName = &svc
		results = append(results, result)
	}

	if err = rows.Err(); err != nil {
		repo.logger.Error("Row iteration error", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	repo.logger.Info("Subscriptions sum calculated successfully",
		zap.Int("results_count", len(results)))
	return results, nil
}
