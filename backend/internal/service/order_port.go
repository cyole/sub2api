package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id int64) (*Order, error)
	GetByOrderNo(ctx context.Context, orderNo string) (*Order, error)
	Update(ctx context.Context, order *Order) error
	ListByUserID(ctx context.Context, userID int64, params pagination.PaginationParams) ([]Order, *pagination.PaginationResult, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	UpdatePaymentInfo(ctx context.Context, id int64, tradeNo string, paidAt time.Time) error
}

type Order struct {
	ID              int64
	OrderNo         string
	UserID          int64
	PlanID          int64
	AmountCNY       float64
	Status          string // pending/paid/failed/cancelled
	PaymentMethod   string
	PaymentTradeNo  *string
	ExpiresAt       *time.Time
	PaidAt          *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time

	User *User
	Plan *SubscriptionPlan
}
