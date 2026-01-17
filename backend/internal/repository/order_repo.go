package repository

import (
	"context"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/order"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type orderRepository struct {
	client *dbent.Client
}

func NewOrderRepository(client *dbent.Client) service.OrderRepository {
	return &orderRepository{client: client}
}

func (r *orderRepository) Create(ctx context.Context, o *service.Order) error {
	client := clientFromContext(ctx, r.client)
	builder := client.Order.Create().
		SetOrderNo(o.OrderNo).
		SetUserID(o.UserID).
		SetPlanID(o.PlanID).
		SetAmountCny(o.AmountCNY).
		SetStatus(o.Status).
		SetPaymentMethod(o.PaymentMethod).
		SetNillablePaymentTradeNo(o.PaymentTradeNo).
		SetNillableExpiresAt(o.ExpiresAt).
		SetNillablePaidAt(o.PaidAt)

	created, err := builder.Save(ctx)
	if err == nil {
		o.ID = created.ID
		o.CreatedAt = created.CreatedAt
		o.UpdatedAt = created.UpdatedAt
	}
	return err
}

func (r *orderRepository) GetByID(ctx context.Context, id int64) (*service.Order, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.Order.Query().
		Where(order.IDEQ(id)).
		WithUser().
		WithPlan(func(q *dbent.SubscriptionPlanQuery) {
			q.WithGroup()
		}).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrOrderNotFound
		}
		return nil, err
	}
	return orderEntityToService(m), nil
}

func (r *orderRepository) GetByOrderNo(ctx context.Context, orderNo string) (*service.Order, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.Order.Query().
		Where(order.OrderNoEQ(orderNo)).
		WithUser().
		WithPlan(func(q *dbent.SubscriptionPlanQuery) {
			q.WithGroup()
		}).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrOrderNotFound
		}
		return nil, err
	}
	return orderEntityToService(m), nil
}

func (r *orderRepository) Update(ctx context.Context, o *service.Order) error {
	client := clientFromContext(ctx, r.client)
	up := client.Order.UpdateOneID(o.ID).
		SetStatus(o.Status).
		SetNillablePaymentTradeNo(o.PaymentTradeNo).
		SetNillableExpiresAt(o.ExpiresAt).
		SetNillablePaidAt(o.PaidAt)

	updated, err := up.Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrOrderNotFound
		}
		return err
	}
	o.UpdatedAt = updated.UpdatedAt
	return nil
}

func (r *orderRepository) ListByUserID(ctx context.Context, userID int64, params pagination.PaginationParams) ([]service.Order, *pagination.PaginationResult, error) {
	client := clientFromContext(ctx, r.client)
	q := client.Order.Query().
		Where(order.UserIDEQ(userID))

	total, err := q.Count(ctx)
	if err != nil {
		return nil, nil, err
	}

	orders, err := q.
		WithUser().
		WithPlan(func(q *dbent.SubscriptionPlanQuery) {
			q.WithGroup()
		}).
		Offset(params.Offset()).
		Limit(params.Limit()).
		Order(dbent.Desc(order.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, nil, err
	}

	outOrders := orderEntitiesToService(orders)
	return outOrders, paginationResultFromTotal(int64(total), params), nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.Order.UpdateOneID(id).
		SetStatus(status).
		Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrOrderNotFound
		}
		return err
	}
	return nil
}

func (r *orderRepository) UpdatePaymentInfo(ctx context.Context, id int64, tradeNo string, paidAt time.Time) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.Order.UpdateOneID(id).
		SetPaymentTradeNo(tradeNo).
		SetPaidAt(paidAt).
		SetStatus(service.OrderStatusPaid).
		Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrOrderNotFound
		}
		return err
	}
	return nil
}

func orderEntityToService(m *dbent.Order) *service.Order {
	if m == nil {
		return nil
	}
	out := &service.Order{
		ID:             m.ID,
		OrderNo:        m.OrderNo,
		UserID:         m.UserID,
		PlanID:         m.PlanID,
		AmountCNY:      m.AmountCny,
		Status:         m.Status,
		PaymentMethod:  m.PaymentMethod,
		PaymentTradeNo: m.PaymentTradeNo,
		ExpiresAt:      m.ExpiresAt,
		PaidAt:         m.PaidAt,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
	if m.Edges.User != nil {
		out.User = userEntityToService(m.Edges.User)
	}
	if m.Edges.Plan != nil {
		out.Plan = subscriptionPlanEntityToService(m.Edges.Plan)
	}
	return out
}

func orderEntitiesToService(models []*dbent.Order) []service.Order {
	out := make([]service.Order, 0, len(models))
	for i := range models {
		if s := orderEntityToService(models[i]); s != nil {
			out = append(out, *s)
		}
	}
	return out
}
