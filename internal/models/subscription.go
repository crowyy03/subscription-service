package models

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ServiceName string     `json:"service_name" db:"service_name" binding:"required"`
	Price       int        `json:"price" db:"price" binding:"required,min=1"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id" binding:"required"`
	StartDate   time.Time  `json:"start_date" db:"start_date" binding:"required"`
	EndDate     *time.Time `json:"end_date,omitempty" db:"end_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" binding:"required"`
	Price       int       `json:"price" binding:"required,min=1"`
	UserID      uuid.UUID `json:"user_id" binding:"required"`
	StartDate   string    `json:"start_date" binding:"required"` // формат "MM-YYYY"
	EndDate     *string   `json:"end_date,omitempty"`            // формат "MM-YYYY"
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty"`
	Price       *int    `json:"price,omitempty" binding:"omitempty,min=1"`
	StartDate   *string `json:"start_date,omitempty"` // формат "MM-YYYY"
	EndDate     *string `json:"end_date,omitempty"`   // формат "MM-YYYY"
}

type SubscriptionFilter struct {
	UserID      *uuid.UUID `form:"user_id"`
	ServiceName *string    `form:"service_name"`
	StartDate   *time.Time `form:"start_date"`
	EndDate     *time.Time `form:"end_date"`
}

type CostCalculationRequest struct {
	UserID      *uuid.UUID `form:"user_id" binding:"required"`
	ServiceName *string    `form:"service_name"`
	StartDate   time.Time  `form:"start_date" binding:"required"`
	EndDate     time.Time  `form:"end_date" binding:"required"`
}

type CostCalculationResponse struct {
	TotalCost int `json:"total_cost"`
	Period    struct {
		StartDate time.Time `json:"start_date"`
		EndDate   time.Time `json:"end_date"`
	} `json:"period"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	ServiceName *string    `json:"service_name,omitempty"`
}
