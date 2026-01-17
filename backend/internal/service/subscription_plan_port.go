package service

import "context"

type SubscriptionPlanRepository interface {
	Create(ctx context.Context, plan *SubscriptionPlan) error
	GetByID(ctx context.Context, id int64) (*SubscriptionPlan, error)
	Update(ctx context.Context, plan *SubscriptionPlan) error
	Delete(ctx context.Context, id int64) error
	ListAvailable(ctx context.Context) ([]SubscriptionPlan, error)
}

type SubscriptionPlan struct {
	ID           int64
	Name         string
	Description  string
	GroupID      int64
	PriceUSD     float64
	PriceCNY     float64
	ValidityDays int
	Status       string
	SortOrder    int
	CreatedAt    int64
	UpdatedAt    int64

	Group *Group
}
