package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// PaymentHandler 支付相关接口处理器
type PaymentHandler struct {
	planService    *service.SubscriptionPlanService
	orderService   *service.OrderService
	paymentService *service.PaymentService
}

// NewPaymentHandler 创建支付处理器
func NewPaymentHandler(
	planService *service.SubscriptionPlanService,
	orderService *service.OrderService,
	paymentService *service.PaymentService,
) *PaymentHandler {
	return &PaymentHandler{
		planService:    planService,
		orderService:   orderService,
		paymentService: paymentService,
	}
}

// ListPlans 获取可用套餐列表
// GET /api/v1/plans
func (h *PaymentHandler) ListPlans(c *gin.Context) {
	plans, err := h.planService.ListAvailablePlans(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.SubscriptionPlan, 0, len(plans))
	for i := range plans {
		out = append(out, *dto.SubscriptionPlanFromService(&plans[i]))
	}
	response.Success(c, out)
}

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	PlanID int64 `json:"plan_id" binding:"required"`
}

// CreateOrder 创建订单
// POST /api/v1/orders
func (h *PaymentHandler) CreateOrder(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	// 创建订单
	order, err := h.orderService.CreateOrder(c.Request.Context(), &service.CreateOrderInput{
		UserID: subject.UserID,
		PlanID: req.PlanID,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	// 获取套餐信息
	plan, err := h.planService.GetByID(c.Request.Context(), order.PlanID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	// 创建支付URL
	paymentURL, err := h.paymentService.CreateAlipayPayment(c.Request.Context(), &service.CreateAlipayPaymentInput{
		OrderNo: order.OrderNo,
		Amount:  order.AmountCNY,
		Subject: plan.Name,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{
		"order":       dto.OrderFromService(order),
		"payment_url": paymentURL,
	})
}

// ListOrders 查询用户订单列表
// GET /api/v1/orders
func (h *PaymentHandler) ListOrders(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	// 获取分页参数
	page := 1
	pageSize := 20
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if sizeStr := c.Query("page_size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			pageSize = s
		}
	}

	orders, pagination, err := h.orderService.ListByUserID(c.Request.Context(), subject.UserID, page, pageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.Order, 0, len(orders))
	for i := range orders {
		out = append(out, *dto.OrderFromService(&orders[i]))
	}

	response.Success(c, gin.H{
		"orders":     out,
		"pagination": pagination,
	})
}

// GetOrder 查询订单状态
// GET /api/v1/orders/:order_no
func (h *PaymentHandler) GetOrder(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	orderNo := c.Param("order_no")
	order, err := h.orderService.GetByOrderNo(c.Request.Context(), orderNo)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	// 验证订单属于当前用户
	if order.UserID != subject.UserID {
		response.Forbidden(c, "Order does not belong to current user")
		return
	}

	response.Success(c, dto.OrderFromService(order))
}

// AlipayCallback 支付宝支付回调
// POST /api/v1/payments/alipay/callback
func (h *PaymentHandler) AlipayCallback(c *gin.Context) {
	// 获取所有参数
	params := make(map[string]string)
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}

	// 从POST body获取参数（支付宝可能使用POST）
	if c.Request.Method == http.MethodPost {
		if err := c.Request.ParseForm(); err == nil {
			for k, v := range c.Request.PostForm {
				if len(v) > 0 {
					params[k] = v[0]
				}
			}
		}
	}

	// 验证签名
	if err := h.paymentService.VerifyAlipayCallback(c.Request.Context(), params); err != nil {
		response.BadRequest(c, "Invalid signature")
		return
	}

	// 获取订单号和交易号
	orderNo := params["out_trade_no"]
	tradeNo := params["trade_no"]
	tradeStatus := params["trade_status"]

	// 只处理交易成功的情况
	if tradeStatus != "TRADE_SUCCESS" && tradeStatus != "TRADE_FINISHED" {
		c.String(http.StatusOK, "success")
		return
	}

	// 获取金额
	amount := 0.0
	if totalAmount, ok := params["total_amount"]; ok {
		if parsed, err := strconv.ParseFloat(totalAmount, 64); err == nil {
			amount = parsed
		}
	}

	// 处理支付成功
	notifyData := make(map[string]interface{})
	for k, v := range params {
		notifyData[k] = v
	}

	if err := h.paymentService.ProcessPaymentSuccess(c.Request.Context(), orderNo, tradeNo, amount, notifyData); err != nil {
		// 记录错误但返回success，避免支付宝重复回调
		c.String(http.StatusOK, "success")
		return
	}

	// 处理订单回调
	if err := h.orderService.ProcessPaymentCallback(c.Request.Context(), orderNo, tradeNo, amount); err != nil {
		// 记录错误但返回success
		c.String(http.StatusOK, "success")
		return
	}

	c.String(http.StatusOK, "success")
}
