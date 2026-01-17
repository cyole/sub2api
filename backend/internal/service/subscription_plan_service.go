package service

import "context"

// SubscriptionPlanService 订阅套餐服务
type SubscriptionPlanService struct {
	planRepo SubscriptionPlanRepository
}

// NewSubscriptionPlanService 创建订阅套餐服务
func NewSubscriptionPlanService(planRepo SubscriptionPlanRepository) *SubscriptionPlanService {
	return &SubscriptionPlanService{
		planRepo: planRepo,
	}
}

// ListAvailablePlans 获取可用套餐列表
func (s *SubscriptionPlanService) ListAvailablePlans(ctx context.Context) ([]SubscriptionPlan, error) {
	return s.planRepo.ListAvailable(ctx)
}

// GetByID 根据ID获取套餐
func (s *SubscriptionPlanService) GetByID(ctx context.Context, id int64) (*SubscriptionPlan, error) {
	return s.planRepo.GetByID(ctx, id)
}
