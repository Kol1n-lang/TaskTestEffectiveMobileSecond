package subscription_repo

import (
	"TaskTestEffectiveMobileSecond/internal/core/entities"
	"TaskTestEffectiveMobileSecond/internal/core/validators"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
)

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

	_, err := repo.db.Exec(`
        INSERT INTO services (name)
        VALUES ($1)
        ON CONFLICT (name) DO NOTHING
    `, serviceName)
	if err != nil {
		repo.logger.Error("Failed to insert service", zap.Error(err))
		return "", err
	}

	err = repo.db.QueryRow(`SELECT id FROM services WHERE name = $1`, serviceName).Scan(&serviceID)
	if err != nil {
		repo.logger.Error("Failed to select service ID", zap.Error(err))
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
	err = repo.db.QueryRow(`
        INSERT INTO subscriptions (service_id, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id
    `, serviceID, price, userID, startDateParse, endDateParse).Scan(&subscriptionID)
	if err != nil {
		repo.logger.Error("Failed to insert subscription", zap.Error(err))
		return "", err
	}

	repo.logger.Info("Subscription created", zap.String("subscription_id", subscriptionID))
	return subscriptionID, nil
}

func (repo *SubscriptionRepo) DeleteSubscriptionByUUID(subscriptionUUID string) error {
	repo.logger.Debug("Deleting subscription from DB", zap.String("subscription_id", subscriptionUUID))

	res, err := repo.db.Exec(`DELETE FROM subscriptions WHERE id = $1`, subscriptionUUID)
	if err != nil {
		repo.logger.Error("Failed to execute DELETE", zap.String("subscription_id", subscriptionUUID), zap.Error(err))
		return fmt.Errorf("internal server error")
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		repo.logger.Error("Failed to get rows affected", zap.Error(err))
		return fmt.Errorf("internal server error")
	}

	if rowsAffected == 0 {
		repo.logger.Warn("Subscription not found in DB", zap.String("subscription_id", subscriptionUUID))
		return sql.ErrNoRows
	}

	repo.logger.Info("Subscription deleted from DB", zap.String("subscription_id", subscriptionUUID))
	return nil
}

func (repo *SubscriptionRepo) GetSubscriptionByUUID(subscriptionUUID string) (*entities.Subscription, error) {
	repo.logger.Debug("Fetching subscription from DB", zap.String("subscription_id", subscriptionUUID))

	var subscription entities.Subscription
	err := repo.db.QueryRow(`
        SELECT subscriptions_table.id, services_table.name, subscriptions_table.price, subscriptions_table.user_id,
               subscriptions_table.start_date, subscriptions_table.end_date,
               subscriptions_table.created_at, subscriptions_table.updated_at
        FROM subscriptions AS subscriptions_table
        JOIN services AS services_table ON subscriptions_table.service_id = services_table.id
        WHERE subscriptions_table.id = $1
    `, subscriptionUUID).Scan(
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

	if subscription.ServiceName != nil {
		err := repo.db.QueryRow(`
            INSERT INTO services (name)
            VALUES ($1)
            ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
            RETURNING id
        `, *subscription.ServiceName).Scan(&serviceID)
		if err != nil {
			repo.logger.Error("Failed to insert/get service", zap.Error(err))
			return nil, fmt.Errorf("internal server error")
		}
	} else {
		err := repo.db.QueryRow(`
            SELECT service_id
            FROM subscriptions
            WHERE id = $1
        `, subscription.ID).Scan(&serviceID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				repo.logger.Warn("Subscription not found", zap.String("subscription_id", subscription.ID))
				return nil, sql.ErrNoRows
			}
			repo.logger.Error("Failed to fetch service_id", zap.Error(err))
			return nil, fmt.Errorf("internal server error")
		}
	}

	var parsedStartDate *time.Time
	var parsedEndDate *time.Time

	if subscription.StartDate != nil {
		startDate, err := time.Parse("01-2006", *subscription.StartDate)
		if err != nil {
			return nil, fmt.Errorf("invalid start_date format, expected MM-YYYY")
		}
		parsedStartDate = &startDate
	}

	if subscription.EndDate != nil {
		endDate, err := time.Parse("01-2006", *subscription.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end_date format, expected MM-YYYY")
		}
		parsedEndDate = &endDate
	}

	query := `
        UPDATE subscriptions AS subscriptions_table
        SET 
            price      = COALESCE($1, subscriptions_table.price),
            start_date = COALESCE($2, subscriptions_table.start_date),
            end_date   = COALESCE($3, subscriptions_table.end_date),
            service_id = $4,
            updated_at = now()
        FROM services AS services_table
        WHERE subscriptions_table.id = $5
          AND services_table.id = subscriptions_table.service_id
        RETURNING subscriptions_table.id,
                  services_table.name,
                  subscriptions_table.price,
                  subscriptions_table.user_id,
                  subscriptions_table.start_date,
                  subscriptions_table.end_date,
                  subscriptions_table.created_at,
                  subscriptions_table.updated_at
    `

	var updated entities.Subscription
	err := repo.db.QueryRow(query,
		subscription.Price,
		parsedStartDate,
		parsedEndDate,
		serviceID,
		subscription.ID,
	).Scan(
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
		if errors.Is(err, sql.ErrNoRows) {
			repo.logger.Warn("Subscription not found", zap.String("subscription_id", subscription.ID))
			return nil, sql.ErrNoRows
		}
		repo.logger.Error("Failed to update subscription", zap.Error(err))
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

	rows, err := repo.db.Query(`
		SELECT subscriptions_table.id,
		       services_table.name,
		       subscriptions_table.price,
		       subscriptions_table.user_id,
		       subscriptions_table.start_date,
		       subscriptions_table.end_date,
		       subscriptions_table.created_at,
		       subscriptions_table.updated_at
		FROM subscriptions AS subscriptions_table
		JOIN services AS services_table ON subscriptions_table.service_id = services_table.id
		ORDER BY subscriptions_table.created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		repo.logger.Error("Failed to fetch subscriptions list", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			repo.logger.Warn("Failed to close rows", zap.Error(err))
		}
	}(rows)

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
		zap.Time("start_date", *startDate),
		zap.Time("end_date", *endDate),
		zap.String("user_id", userID),
		zap.String("service_name", serviceName),
	)

	var queryBuilder strings.Builder
	args := []interface{}{*startDate, *endDate}
	argIndex := 3 // начнем с 3, так как первые два placeholders уже заняты

	queryBuilder.WriteString(`
		SELECT 
			subscriptions.user_id,
			services.name,
			SUM(
				subscriptions.price *
				(
					EXTRACT(YEAR FROM age(LEAST(subscriptions.end_date, $2), GREATEST(subscriptions.start_date, $1))) * 12 +
					EXTRACT(MONTH FROM age(LEAST(subscriptions.end_date, $2), GREATEST(subscriptions.start_date, $1))) + 1
				)
			) AS total_sum
		FROM subscriptions
		JOIN services ON subscriptions.service_id = services.id
		WHERE subscriptions.start_date <= $2
		  AND subscriptions.end_date >= $1
	`)

	if userID != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND subscriptions.user_id = $%d", argIndex))
		args = append(args, userID)
		argIndex++
	}
	if serviceName != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND services.name = $%d", argIndex))
		args = append(args, serviceName)
		argIndex++
	}

	queryBuilder.WriteString(" GROUP BY subscriptions.user_id, services.name")

	rows, err := repo.db.Query(queryBuilder.String(), args...)
	if err != nil {
		repo.logger.Error("Failed to execute sum query", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			repo.logger.Warn("Failed to close rows", zap.Error(err))
		}
	}(rows)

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

	return results, nil
}
