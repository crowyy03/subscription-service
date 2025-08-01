package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"subscription-service/internal/models"
	"subscription-service/internal/repository"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type SubscriptionService struct {
	repo   repository.SubscriptionRepositoryInterface
	logger *logrus.Logger
}

func NewSubscriptionService(repo repository.SubscriptionRepositoryInterface, logger *logrus.Logger) *SubscriptionService {
	return &SubscriptionService{
		repo:   repo,
		logger: logger,
	}
}

func (s *SubscriptionService) Create(req *models.CreateSubscriptionRequest) (*models.Subscription, error) {
	startDate, err := s.parseDate(req.StartDate)
	if err != nil {
		s.logger.WithError(err).Error("Failed to parse start date")
		return nil, fmt.Errorf("invalid start_date format: %w", err)
	}

	var endDate *time.Time
	if req.EndDate != nil {
		parsedEndDate, err := s.parseDate(*req.EndDate)
		if err != nil {
			s.logger.WithError(err).Error("Failed to parse end date")
			return nil, fmt.Errorf("invalid end_date format: %w", err)
		}
		endDate = &parsedEndDate
	}

	subscription := &models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	err = s.repo.Create(subscription)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("subscription_id", subscription.ID).Info("Subscription created in service")
	return subscription, nil
}

func (s *SubscriptionService) GetByID(id uuid.UUID) (*models.Subscription, error) {
	subscription, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if subscription == nil {
		s.logger.WithField("subscription_id", id).Warn("Subscription not found in service")
		return nil, fmt.Errorf("subscription not found")
	}

	return subscription, nil
}

func (s *SubscriptionService) Update(id uuid.UUID, req *models.UpdateSubscriptionRequest) error {
	updates := make(map[string]interface{})

	if req.ServiceName != nil {
		updates["service_name"] = *req.ServiceName
	}

	if req.Price != nil {
		updates["price"] = *req.Price
	}

	if req.StartDate != nil {
		startDate, err := s.parseDate(*req.StartDate)
		if err != nil {
			s.logger.WithError(err).Error("Failed to parse start date in update")
			return fmt.Errorf("invalid start_date format: %w", err)
		}
		updates["start_date"] = startDate
	}

	if req.EndDate != nil {
		if *req.EndDate == "" {
			updates["end_date"] = nil
		} else {
			endDate, err := s.parseDate(*req.EndDate)
			if err != nil {
				s.logger.WithError(err).Error("Failed to parse end date in update")
				return fmt.Errorf("invalid end_date format: %w", err)
			}
			updates["end_date"] = endDate
		}
	}

	err := s.repo.Update(id, updates)
	if err != nil {
		return err
	}

	s.logger.WithField("subscription_id", id).Info("Subscription updated in service")
	return nil
}

func (s *SubscriptionService) Delete(id uuid.UUID) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}

	s.logger.WithField("subscription_id", id).Info("Subscription deleted in service")
	return nil
}

func (s *SubscriptionService) List(filter *models.SubscriptionFilter, limit, offset int) ([]*models.Subscription, error) {
	subscriptions, err := s.repo.List(filter, limit, offset)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("count", len(subscriptions)).Info("Subscriptions listed in service")
	return subscriptions, nil
}

func (s *SubscriptionService) CalculateTotalCost(req *models.CostCalculationRequest) (*models.CostCalculationResponse, error) {
	totalCost, err := s.repo.CalculateTotalCost(req)
	if err != nil {
		return nil, err
	}

	response := &models.CostCalculationResponse{
		TotalCost:   totalCost,
		UserID:      req.UserID,
		ServiceName: req.ServiceName,
	}
	response.Period.StartDate = req.StartDate
	response.Period.EndDate = req.EndDate

	s.logger.WithFields(logrus.Fields{
		"user_id":      req.UserID,
		"service_name": req.ServiceName,
		"total_cost":   totalCost,
	}).Info("Total cost calculated in service")

	return response, nil
}

func (s *SubscriptionService) parseDate(dateStr string) (time.Time, error) {
	parts := strings.Split(dateStr, "-")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("invalid date format, expected MM-YYYY")
	}

	month, err := strconv.Atoi(parts[0])
	if err != nil || month < 1 || month > 12 {
		return time.Time{}, fmt.Errorf("invalid month")
	}

	year, err := strconv.Atoi(parts[1])
	if err != nil || year < 1900 || year > 2100 {
		return time.Time{}, fmt.Errorf("invalid year")
	}

	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC), nil
}
