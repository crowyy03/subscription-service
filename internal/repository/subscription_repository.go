package repository

import (
	"database/sql"
	"fmt"
	"time"

	"subscription-service/internal/models"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type SubscriptionRepository struct {
	db     *sql.DB
	logger *logrus.Logger
}

func NewSubscriptionRepository(db *sql.DB, logger *logrus.Logger) *SubscriptionRepository {
	return &SubscriptionRepository{
		db:     db,
		logger: logger,
	}
}

func (r *SubscriptionRepository) Create(subscription *models.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	now := time.Now()
	subscription.ID = uuid.New()
	subscription.CreatedAt = now
	subscription.UpdatedAt = now

	_, err := r.db.Exec(query,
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
		r.logger.WithError(err).Error("Failed to create subscription")
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	r.logger.WithField("subscription_id", subscription.ID).Info("Subscription created successfully")
	return nil
}

func (r *SubscriptionRepository) GetByID(id uuid.UUID) (*models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE id = $1
	`

	var subscription models.Subscription
	err := r.db.QueryRow(query, id).Scan(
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
		if err == sql.ErrNoRows {
			r.logger.WithField("subscription_id", id).Warn("Subscription not found")
			return nil, nil
		}
		r.logger.WithError(err).Error("Failed to get subscription by ID")
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &subscription, nil
}

func (r *SubscriptionRepository) Update(id uuid.UUID, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	updates["updated_at"] = time.Now()

	query := "UPDATE subscriptions SET "
	args := []interface{}{}
	argIndex := 1

	for field, value := range updates {
		if argIndex > 1 {
			query += ", "
		}
		query += fmt.Sprintf("%s = $%d", field, argIndex)
		args = append(args, value)
		argIndex++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argIndex)
	args = append(args, id)

	result, err := r.db.Exec(query, args...)
	if err != nil {
		r.logger.WithError(err).Error("Failed to update subscription")
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		r.logger.WithField("subscription_id", id).Warn("No subscription found to update")
		return fmt.Errorf("subscription not found")
	}

	r.logger.WithField("subscription_id", id).Info("Subscription updated successfully")
	return nil
}

func (r *SubscriptionRepository) Delete(id uuid.UUID) error {
	query := "DELETE FROM subscriptions WHERE id = $1"

	result, err := r.db.Exec(query, id)
	if err != nil {
		r.logger.WithError(err).Error("Failed to delete subscription")
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		r.logger.WithField("subscription_id", id).Warn("No subscription found to delete")
		return fmt.Errorf("subscription not found")
	}

	r.logger.WithField("subscription_id", id).Info("Subscription deleted successfully")
	return nil
}

func (r *SubscriptionRepository) List(filter *models.SubscriptionFilter, limit, offset int) ([]*models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIndex)
		args = append(args, "%"+*filter.ServiceName+"%")
		argIndex++
	}

	if filter.StartDate != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, *filter.StartDate)
		argIndex++
	}

	if filter.EndDate != nil {
		query += fmt.Sprintf(" AND (end_date IS NULL OR end_date <= $%d)", argIndex)
		args = append(args, *filter.EndDate)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, limit)
		argIndex++
	}

	if offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, offset)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		r.logger.WithError(err).Error("Failed to list subscriptions")
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []*models.Subscription
	for rows.Next() {
		var subscription models.Subscription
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
			r.logger.WithError(err).Error("Failed to scan subscription row")
			continue
		}
		subscriptions = append(subscriptions, &subscription)
	}

	r.logger.WithField("count", len(subscriptions)).Info("Subscriptions listed successfully")
	return subscriptions, nil
}

func (r *SubscriptionRepository) CalculateTotalCost(filter *models.CostCalculationRequest) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions 
		WHERE user_id = $1 
		AND start_date <= $2 
		AND (end_date IS NULL OR end_date >= $3)
	`

	args := []interface{}{*filter.UserID, filter.EndDate, filter.StartDate}

	if filter.ServiceName != nil {
		query += " AND service_name = $4"
		args = append(args, *filter.ServiceName)
	}

	var totalCost int
	err := r.db.QueryRow(query, args...).Scan(&totalCost)
	if err != nil {
		r.logger.WithError(err).Error("Failed to calculate total cost")
		return 0, fmt.Errorf("failed to calculate total cost: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"user_id":      filter.UserID,
		"service_name": filter.ServiceName,
		"total_cost":   totalCost,
	}).Info("Total cost calculated successfully")

	return totalCost, nil
}
