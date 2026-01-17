package service

import (
	"context"
	"time"
)

type PaymentTransactionRepository interface {
	Create(ctx context.Context, tx *PaymentTransaction) error
	GetByID(ctx context.Context, id int64) (*PaymentTransaction, error)
	GetByTradeNo(ctx context.Context, tradeNo string) (*PaymentTransaction, error)
	GetByOrderID(ctx context.Context, orderID int64) (*PaymentTransaction, error)
	Update(ctx context.Context, tx *PaymentTransaction) error
	UpdateStatus(ctx context.Context, id int64, status string, notifyData map[string]interface{}, notifiedAt time.Time) error
}

type PaymentTransaction struct {
	ID          int64
	OrderID     int64
	TradeNo     string
	OutTradeNo  string
	Amount      float64
	Status      string // pending/success/failed
	NotifyData  map[string]interface{}
	NotifiedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Order *Order
}
