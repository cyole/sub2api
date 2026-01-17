package repository

import (
	"context"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymenttransaction"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type paymentTransactionRepository struct {
	client *dbent.Client
}

func NewPaymentTransactionRepository(client *dbent.Client) service.PaymentTransactionRepository {
	return &paymentTransactionRepository{client: client}
}

func (r *paymentTransactionRepository) Create(ctx context.Context, tx *service.PaymentTransaction) error {
	client := clientFromContext(ctx, r.client)
	builder := client.PaymentTransaction.Create().
		SetOrderID(tx.OrderID).
		SetTradeNo(tx.TradeNo).
		SetOutTradeNo(tx.OutTradeNo).
		SetAmount(tx.Amount).
		SetStatus(tx.Status).
		SetNillableNotifiedAt(tx.NotifiedAt)

	if tx.NotifyData != nil {
		builder.SetNotifyData(tx.NotifyData)
	}

	created, err := builder.Save(ctx)
	if err == nil {
		tx.ID = created.ID
		tx.CreatedAt = created.CreatedAt
		tx.UpdatedAt = created.UpdatedAt
	}
	return err
}

func (r *paymentTransactionRepository) GetByID(ctx context.Context, id int64) (*service.PaymentTransaction, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.PaymentTransaction.Query().
		Where(paymenttransaction.IDEQ(id)).
		WithOrder().
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrPaymentTransactionNotFound
		}
		return nil, err
	}
	return paymentTransactionEntityToService(m), nil
}

func (r *paymentTransactionRepository) GetByTradeNo(ctx context.Context, tradeNo string) (*service.PaymentTransaction, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.PaymentTransaction.Query().
		Where(paymenttransaction.TradeNoEQ(tradeNo)).
		WithOrder().
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrPaymentTransactionNotFound
		}
		return nil, err
	}
	return paymentTransactionEntityToService(m), nil
}

func (r *paymentTransactionRepository) GetByOrderID(ctx context.Context, orderID int64) (*service.PaymentTransaction, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.PaymentTransaction.Query().
		Where(paymenttransaction.OrderIDEQ(orderID)).
		WithOrder().
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrPaymentTransactionNotFound
		}
		return nil, err
	}
	return paymentTransactionEntityToService(m), nil
}

func (r *paymentTransactionRepository) Update(ctx context.Context, tx *service.PaymentTransaction) error {
	client := clientFromContext(ctx, r.client)
	up := client.PaymentTransaction.UpdateOneID(tx.ID).
		SetStatus(tx.Status).
		SetNillableNotifiedAt(tx.NotifiedAt)

	if tx.NotifyData != nil {
		up.SetNotifyData(tx.NotifyData)
	}

	updated, err := up.Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrPaymentTransactionNotFound
		}
		return err
	}
	tx.UpdatedAt = updated.UpdatedAt
	return nil
}

func (r *paymentTransactionRepository) UpdateStatus(ctx context.Context, id int64, status string, notifyData map[string]interface{}, notifiedAt time.Time) error {
	client := clientFromContext(ctx, r.client)
	up := client.PaymentTransaction.UpdateOneID(id).
		SetStatus(status).
		SetNotifiedAt(notifiedAt)

	if notifyData != nil {
		up.SetNotifyData(notifyData)
	}

	_, err := up.Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrPaymentTransactionNotFound
		}
		return err
	}
	return nil
}

func paymentTransactionEntityToService(m *dbent.PaymentTransaction) *service.PaymentTransaction {
	if m == nil {
		return nil
	}
	out := &service.PaymentTransaction{
		ID:         m.ID,
		OrderID:    m.OrderID,
		TradeNo:    m.TradeNo,
		OutTradeNo: m.OutTradeNo,
		Amount:     m.Amount,
		Status:     m.Status,
		NotifyData: m.NotifyData,
		NotifiedAt: m.NotifiedAt,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
	if m.Edges.Order != nil {
		out.Order = orderEntityToService(m.Edges.Order)
	}
	return out
}
