package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/alipay"
)

// PaymentService 支付服务
type PaymentService struct {
	orderRepo              OrderRepository
	paymentTransactionRepo PaymentTransactionRepository
	alipayClient           AlipayClient
}

// AlipayClient 支付宝客户端接口
type AlipayClient interface {
	CreatePagePay(ctx context.Context, orderNo string, amount float64, subject string) (string, error)
	VerifyCallback(ctx context.Context, params map[string]string) error
}

// NewPaymentService 创建支付服务
func NewPaymentService(
	orderRepo OrderRepository,
	paymentTransactionRepo PaymentTransactionRepository,
	alipayClient AlipayClient,
) *PaymentService {
	return &PaymentService{
		orderRepo:              orderRepo,
		paymentTransactionRepo: paymentTransactionRepo,
		alipayClient:           alipayClient,
	}
}

// CreateAlipayPaymentInput 创建支付宝支付输入
type CreateAlipayPaymentInput struct {
	OrderNo string
	Amount  float64
	Subject string
}

// CreateAlipayPayment 创建支付宝支付请求
func (s *PaymentService) CreateAlipayPayment(ctx context.Context, input *CreateAlipayPaymentInput) (string, error) {
	if s.alipayClient == nil {
		return "", fmt.Errorf("alipay client not configured")
	}
	// 生成支付URL
	paymentURL, err := s.alipayClient.CreatePagePay(ctx, input.OrderNo, input.Amount, input.Subject)
	if err != nil {
		return "", fmt.Errorf("create alipay payment: %w", err)
	}

	return paymentURL, nil
}

// VerifyAlipayCallback 验证支付宝回调签名
func (s *PaymentService) VerifyAlipayCallback(ctx context.Context, params map[string]string) error {
	if s.alipayClient == nil {
		return fmt.Errorf("alipay client not configured")
	}
	return s.alipayClient.VerifyCallback(ctx, params)
}

// ProcessPaymentSuccess 处理支付成功逻辑
func (s *PaymentService) ProcessPaymentSuccess(ctx context.Context, orderNo, tradeNo string, amount float64, notifyData map[string]interface{}) error {
	// 获取订单
	order, err := s.orderRepo.GetByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}

	// 检查是否已有交易记录
	existingTx, err := s.paymentTransactionRepo.GetByTradeNo(ctx, tradeNo)
	if err == nil && existingTx.Status == PaymentTransactionStatusSuccess {
		// 已处理过，直接返回
		return nil
	}

	// 创建或更新交易记录
	now := time.Now()
	tx := &PaymentTransaction{
		OrderID:    order.ID,
		TradeNo:    tradeNo,
		OutTradeNo: orderNo,
		Amount:     amount,
		Status:     PaymentTransactionStatusSuccess,
		NotifyData: notifyData,
		NotifiedAt: &now,
	}

	if existingTx != nil {
		tx.ID = existingTx.ID
		if err := s.paymentTransactionRepo.Update(ctx, tx); err != nil {
			return fmt.Errorf("update payment transaction: %w", err)
		}
	} else {
		if err := s.paymentTransactionRepo.Create(ctx, tx); err != nil {
			return fmt.Errorf("create payment transaction: %w", err)
		}
	}

	return nil
}
