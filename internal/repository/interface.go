package repository

import (
	"subscription-service/internal/models"

	"github.com/google/uuid"
)

type SubscriptionRepositoryInterface interface {
	Create(subscription *models.Subscription) error
	GetByID(id uuid.UUID) (*models.Subscription, error)
	Update(id uuid.UUID, updates map[string]interface{}) error
	Delete(id uuid.UUID) error
	List(filter *models.SubscriptionFilter, limit, offset int) ([]*models.Subscription, error)
	CalculateTotalCost(filter *models.CostCalculationRequest) (int, error)
}
