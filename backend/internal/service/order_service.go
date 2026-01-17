package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/google/uuid"
)

// OrderService 订单服务
type OrderService struct {
	orderRepo          OrderRepository
	planRepo           SubscriptionPlanRepository
	subscriptionService *SubscriptionService
}

// NewOrderService 创建订单服务
func NewOrderService(
	orderRepo OrderRepository,
	planRepo SubscriptionPlanRepository,
	subscriptionService *SubscriptionService,
) *OrderService {
	return &OrderService{
		orderRepo:          orderRepo,
		planRepo:           planRepo,
		subscriptionService: subscriptionService,
	}
}

// CreateOrderInput 创建订单输入
type CreateOrderInput struct {
	UserID int64
	PlanID int64
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(ctx context.Context, input *CreateOrderInput) (*Order, error) {
	// 获取套餐信息
	plan, err := s.planRepo.GetByID(ctx, input.PlanID)
	if err != nil {
		return nil, err
	}

	// 检查套餐状态
	if plan.Status != StatusActive {
		return nil, fmt.Errorf("subscription plan is not available")
	}

	// 生成订单号
	orderNo := generateOrderNo()

	// 创建订单
	order := &Order{
		OrderNo:       orderNo,
		UserID:        input.UserID,
		PlanID:        input.PlanID,
		AmountCNY:     plan.PriceCNY,
		Status:        OrderStatusPending,
		PaymentMethod: "alipay",
		ExpiresAt:     timePtr(time.Now().Add(30 * time.Minute)), // 30分钟过期
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	// 重新获取完整订单信息（包含关联）
	return s.orderRepo.GetByID(ctx, order.ID)
}

// GetByOrderNo 根据订单号获取订单
func (s *OrderService) GetByOrderNo(ctx context.Context, orderNo string) (*Order, error) {
	return s.orderRepo.GetByOrderNo(ctx, orderNo)
}

// ListByUserID 获取用户的订单列表
func (s *OrderService) ListByUserID(ctx context.Context, userID int64, page, pageSize int) ([]Order, *pagination.PaginationResult, error) {
	params := pagination.PaginationParams{Page: page, PageSize: pageSize}
	return s.orderRepo.ListByUserID(ctx, userID, params)
}

// ProcessPaymentCallback 处理支付回调
func (s *OrderService) ProcessPaymentCallback(ctx context.Context, orderNo, tradeNo string, amount float64) error {
	// 获取订单
	order, err := s.orderRepo.GetByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}

	// 检查订单状态
	if order.Status == OrderStatusPaid {
		return ErrOrderAlreadyPaid
	}

	// 验证金额
	if order.AmountCNY != amount {
		return ErrInvalidPaymentAmount
	}

	// 更新订单状态
	now := time.Now()
	if err := s.orderRepo.UpdatePaymentInfo(ctx, order.ID, tradeNo, now); err != nil {
		return err
	}

	// 获取套餐信息
	plan, err := s.planRepo.GetByID(ctx, order.PlanID)
	if err != nil {
		return err
	}

	// 创建或续期订阅
	_, _, err = s.subscriptionService.AssignOrExtendSubscription(ctx, &AssignSubscriptionInput{
		UserID:       order.UserID,
		GroupID:      plan.GroupID,
		ValidityDays: plan.ValidityDays,
		AssignedBy:   0, // 系统分配
		Notes:        fmt.Sprintf("通过订单 %s 购买", orderNo),
	})
	if err != nil {
		return fmt.Errorf("assign subscription: %w", err)
	}

	return nil
}

// generateOrderNo 生成订单号
func generateOrderNo() string {
	timestamp := time.Now().Format("20060102150405")
	uuidStr := uuid.New().String()[:8]
	return fmt.Sprintf("ORDER%s%s", timestamp, uuidStr)
}

func timePtr(t time.Time) *time.Time {
	return &t
}
