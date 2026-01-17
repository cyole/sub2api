package repository

import (
	"context"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/subscriptionplan"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type subscriptionPlanRepository struct {
	client *dbent.Client
}

func NewSubscriptionPlanRepository(client *dbent.Client) service.SubscriptionPlanRepository {
	return &subscriptionPlanRepository{client: client}
}

func (r *subscriptionPlanRepository) Create(ctx context.Context, plan *service.SubscriptionPlan) error {
	client := clientFromContext(ctx, r.client)
	created, err := client.SubscriptionPlan.Create().
		SetName(plan.Name).
		SetNillableDescription(&plan.Description).
		SetGroupID(plan.GroupID).
		SetPriceUsd(plan.PriceUSD).
		SetPriceCny(plan.PriceCNY).
		SetValidityDays(plan.ValidityDays).
		SetStatus(plan.Status).
		SetSortOrder(plan.SortOrder).
		Save(ctx)
	if err == nil {
		plan.ID = created.ID
		plan.CreatedAt = created.CreatedAt.Unix()
		plan.UpdatedAt = created.UpdatedAt.Unix()
	}
	return err
}

func (r *subscriptionPlanRepository) GetByID(ctx context.Context, id int64) (*service.SubscriptionPlan, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.SubscriptionPlan.Query().
		Where(subscriptionplan.IDEQ(id)).
		WithGroup().
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrSubscriptionPlanNotFound
		}
		return nil, err
	}
	return subscriptionPlanEntityToService(m), nil
}

func (r *subscriptionPlanRepository) Update(ctx context.Context, plan *service.SubscriptionPlan) error {
	client := clientFromContext(ctx, r.client)
	up := client.SubscriptionPlan.UpdateOneID(plan.ID).
		SetName(plan.Name).
		SetPriceUsd(plan.PriceUSD).
		SetPriceCny(plan.PriceCNY).
		SetValidityDays(plan.ValidityDays).
		SetStatus(plan.Status).
		SetSortOrder(plan.SortOrder)

	if plan.Description != "" {
		up.SetDescription(plan.Description)
	} else {
		up.ClearDescription()
	}

	updated, err := up.Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrSubscriptionPlanNotFound
		}
		return err
	}
	plan.UpdatedAt = updated.UpdatedAt.Unix()
	return nil
}

func (r *subscriptionPlanRepository) Delete(ctx context.Context, id int64) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.SubscriptionPlan.Delete().Where(subscriptionplan.IDEQ(id)).Exec(ctx)
	return err
}

func (r *subscriptionPlanRepository) ListAvailable(ctx context.Context) ([]service.SubscriptionPlan, error) {
	client := clientFromContext(ctx, r.client)
	plans, err := client.SubscriptionPlan.Query().
		Where(subscriptionplan.StatusEQ(service.StatusActive)).
		WithGroup().
		Order(dbent.Asc(subscriptionplan.FieldSortOrder), dbent.Asc(subscriptionplan.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return subscriptionPlanEntitiesToService(plans), nil
}

func subscriptionPlanEntityToService(m *dbent.SubscriptionPlan) *service.SubscriptionPlan {
	if m == nil {
		return nil
	}
	out := &service.SubscriptionPlan{
		ID:           m.ID,
		Name:         m.Name,
		Description:  derefString(m.Description),
		GroupID:      m.GroupID,
		PriceUSD:     m.PriceUsd,
		PriceCNY:     m.PriceCny,
		ValidityDays: m.ValidityDays,
		Status:       m.Status,
		SortOrder:    m.SortOrder,
		CreatedAt:    m.CreatedAt.Unix(),
		UpdatedAt:    m.UpdatedAt.Unix(),
	}
	if m.Edges.Group != nil {
		out.Group = groupEntityToService(m.Edges.Group)
	}
	return out
}

func subscriptionPlanEntitiesToService(models []*dbent.SubscriptionPlan) []service.SubscriptionPlan {
	out := make([]service.SubscriptionPlan, 0, len(models))
	for i := range models {
		if s := subscriptionPlanEntityToService(models[i]); s != nil {
			out = append(out, *s)
		}
	}
	return out
}
