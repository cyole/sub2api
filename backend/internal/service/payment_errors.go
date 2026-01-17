package service

import infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"

var (
	ErrSubscriptionPlanNotFound    = infraerrors.NotFound("SUBSCRIPTION_PLAN_NOT_FOUND", "subscription plan not found")
	ErrOrderNotFound               = infraerrors.NotFound("ORDER_NOT_FOUND", "order not found")
	ErrPaymentTransactionNotFound  = infraerrors.NotFound("PAYMENT_TRANSACTION_NOT_FOUND", "payment transaction not found")
	ErrOrderAlreadyPaid            = infraerrors.Conflict("ORDER_ALREADY_PAID", "order has already been paid")
	ErrInvalidPaymentAmount        = infraerrors.BadRequest("INVALID_PAYMENT_AMOUNT", "payment amount does not match order amount")
	ErrPaymentVerificationFailed   = infraerrors.BadRequest("PAYMENT_VERIFICATION_FAILED", "payment verification failed")
)

// Order status constants
const (
	OrderStatusPending   = "pending"
	OrderStatusPaid      = "paid"
	OrderStatusFailed    = "failed"
	OrderStatusCancelled = "cancelled"
)

// Payment transaction status constants
const (
	PaymentTransactionStatusPending = "pending"
	PaymentTransactionStatusSuccess = "success"
	PaymentTransactionStatusFailed  = "failed"
)
