package service

import (
	"testing"
	"time"

	"subscription-service/internal/models"
	"subscription-service/internal/repository"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository - мок для репозитория
type MockRepository struct {
	mock.Mock
}

// Убеждаемся, что MockRepository реализует интерфейс
var _ repository.SubscriptionRepositoryInterface = (*MockRepository)(nil)

func (m *MockRepository) Create(subscription *models.Subscription) error {
	args := m.Called(subscription)
	return args.Error(0)
}

func (m *MockRepository) GetByID(id uuid.UUID) (*models.Subscription, error) {
	args := m.Called(id)
	return args.Get(0).(*models.Subscription), args.Error(1)
}

func (m *MockRepository) Update(id uuid.UUID, updates map[string]interface{}) error {
	args := m.Called(id, updates)
	return args.Error(0)
}

func (m *MockRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockRepository) List(filter *models.SubscriptionFilter, limit, offset int) ([]*models.Subscription, error) {
	args := m.Called(filter, limit, offset)
	return args.Get(0).([]*models.Subscription), args.Error(1)
}

func (m *MockRepository) CalculateTotalCost(filter *models.CostCalculationRequest) (int, error) {
	args := m.Called(filter)
	return args.Int(0), args.Error(1)
}

func TestSubscriptionService_Create(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Отключаем логи в тестах

	tests := []struct {
		name    string
		req     *models.CreateSubscriptionRequest
		wantErr bool
	}{
		{
			name: "valid subscription",
			req: &models.CreateSubscriptionRequest{
				ServiceName: "Yandex Plus",
				Price:       400,
				UserID:      uuid.New(),
				StartDate:   "07-2025",
			},
			wantErr: false,
		},
		{
			name: "invalid date format",
			req: &models.CreateSubscriptionRequest{
				ServiceName: "Yandex Plus",
				Price:       400,
				UserID:      uuid.New(),
				StartDate:   "invalid-date",
			},
			wantErr: true,
		},
		{
			name: "invalid month",
			req: &models.CreateSubscriptionRequest{
				ServiceName: "Yandex Plus",
				Price:       400,
				UserID:      uuid.New(),
				StartDate:   "13-2025",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			service := NewSubscriptionService(mockRepo, logger)

			if !tt.wantErr {
				mockRepo.On("Create", mock.AnythingOfType("*models.Subscription")).Return(nil)
			}

			_, err := service.Create(tt.req)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				mockRepo.AssertExpectations(t)
			}
		})
	}
}

func TestSubscriptionService_GetByID(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	mockRepo := new(MockRepository)
	service := NewSubscriptionService(mockRepo, logger)

	id := uuid.New()
	expectedSubscription := &models.Subscription{
		ID:          id,
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      uuid.New(),
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.On("GetByID", id).Return(expectedSubscription, nil)

	subscription, err := service.GetByID(id)

	assert.NoError(t, err)
	assert.Equal(t, expectedSubscription, subscription)
	mockRepo.AssertExpectations(t)
}

func TestSubscriptionService_Update(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	mockRepo := new(MockRepository)
	service := NewSubscriptionService(mockRepo, logger)

	id := uuid.New()
	req := &models.UpdateSubscriptionRequest{
		ServiceName: stringPtr("Netflix"),
		Price:       intPtr(500),
		StartDate:   stringPtr("08-2025"),
	}

	mockRepo.On("Update", id, mock.AnythingOfType("map[string]interface {}")).Return(nil)

	err := service.Update(id, req)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestSubscriptionService_Delete(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	mockRepo := new(MockRepository)
	service := NewSubscriptionService(mockRepo, logger)

	id := uuid.New()

	mockRepo.On("Delete", id).Return(nil)

	err := service.Delete(id)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestSubscriptionService_List(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	mockRepo := new(MockRepository)
	service := NewSubscriptionService(mockRepo, logger)

	filter := &models.SubscriptionFilter{
		UserID: uuidPtr(uuid.New()),
	}
	expectedSubscriptions := []*models.Subscription{
		{
			ID:          uuid.New(),
			ServiceName: "Yandex Plus",
			Price:       400,
			UserID:      *filter.UserID,
			StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	mockRepo.On("List", filter, 10, 0).Return(expectedSubscriptions, nil)

	subscriptions, err := service.List(filter, 10, 0)

	assert.NoError(t, err)
	assert.Equal(t, expectedSubscriptions, subscriptions)
	mockRepo.AssertExpectations(t)
}

func TestSubscriptionService_CalculateTotalCost(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	mockRepo := new(MockRepository)
	service := NewSubscriptionService(mockRepo, logger)

	userID := uuid.New()
	req := &models.CostCalculationRequest{
		UserID:    &userID,
		StartDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
	}

	expectedCost := 1200
	mockRepo.On("CalculateTotalCost", req).Return(expectedCost, nil)

	response, err := service.CalculateTotalCost(req)

	assert.NoError(t, err)
	assert.Equal(t, expectedCost, response.TotalCost)
	assert.Equal(t, req.StartDate, response.Period.StartDate)
	assert.Equal(t, req.EndDate, response.Period.EndDate)
	mockRepo.AssertExpectations(t)
}

func TestSubscriptionService_parseDate(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	mockRepo := new(MockRepository)
	service := NewSubscriptionService(mockRepo, logger)

	tests := []struct {
		name    string
		dateStr string
		want    time.Time
		wantErr bool
	}{
		{
			name:    "valid date",
			dateStr: "07-2025",
			want:    time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name:    "invalid format",
			dateStr: "invalid",
			want:    time.Time{},
			wantErr: true,
		},
		{
			name:    "invalid month",
			dateStr: "13-2025",
			want:    time.Time{},
			wantErr: true,
		},
		{
			name:    "invalid year",
			dateStr: "07-1800",
			want:    time.Time{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.parseDate(tt.dateStr)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// Вспомогательные функции
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

func uuidPtr(u uuid.UUID) *uuid.UUID {
	return &u
}
