-- Sub2API 订阅套餐和订单功能迁移脚本
-- 添加订阅套餐、订单和支付交易功能

-- 1. 创建 subscription_plans 订阅套餐表
CREATE TABLE IF NOT EXISTS subscription_plans (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(100) NOT NULL,
    description     TEXT,
    group_id        BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    price_usd       DECIMAL(20, 8) NOT NULL DEFAULT 0,
    price_cny       DECIMAL(20, 8) NOT NULL DEFAULT 0,
    validity_days   INT NOT NULL DEFAULT 30,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',  -- active/disabled
    sort_order      INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

-- subscription_plans 索引
CREATE INDEX IF NOT EXISTS idx_subscription_plans_group_id ON subscription_plans(group_id);
CREATE INDEX IF NOT EXISTS idx_subscription_plans_status ON subscription_plans(status);
CREATE INDEX IF NOT EXISTS idx_subscription_plans_deleted_at ON subscription_plans(deleted_at);
CREATE INDEX IF NOT EXISTS idx_subscription_plans_sort_order ON subscription_plans(sort_order);

-- 2. 创建 orders 订单表
CREATE TABLE IF NOT EXISTS orders (
    id                  BIGSERIAL PRIMARY KEY,
    order_no            VARCHAR(64) NOT NULL UNIQUE,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id             BIGINT NOT NULL REFERENCES subscription_plans(id) ON DELETE RESTRICT,
    amount_cny          DECIMAL(20, 8) NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending/paid/failed/cancelled
    payment_method      VARCHAR(20) NOT NULL DEFAULT 'alipay',
    payment_trade_no    VARCHAR(64),
    expires_at          TIMESTAMPTZ,  -- 未支付订单过期时间
    paid_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- orders 索引
CREATE INDEX IF NOT EXISTS idx_orders_order_no ON orders(order_no);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_plan_id ON orders(plan_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_payment_trade_no ON orders(payment_trade_no);
CREATE INDEX IF NOT EXISTS idx_orders_expires_at ON orders(expires_at);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);

-- 3. 创建 payment_transactions 支付交易表
CREATE TABLE IF NOT EXISTS payment_transactions (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    trade_no        VARCHAR(64) NOT NULL,  -- 支付宝交易号
    out_trade_no    VARCHAR(64) NOT NULL,   -- 商户订单号
    amount          DECIMAL(20, 8) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending/success/failed
    notify_data     JSONB,  -- 支付宝回调数据
    notified_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- payment_transactions 索引
CREATE INDEX IF NOT EXISTS idx_payment_transactions_order_id ON payment_transactions(order_id);
CREATE INDEX IF NOT EXISTS idx_payment_transactions_trade_no ON payment_transactions(trade_no);
CREATE INDEX IF NOT EXISTS idx_payment_transactions_out_trade_no ON payment_transactions(out_trade_no);
CREATE INDEX IF NOT EXISTS idx_payment_transactions_status ON payment_transactions(status);
