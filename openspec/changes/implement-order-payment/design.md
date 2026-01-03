# 设计文档: 订单与支付系统架构

## 1. 系统架构概览

```
┌─────────────────────────────────────────────────────────────────┐
│                         前端 (Vue 3 PWA)                          │
├─────────────────────────────────────────────────────────────────┤
│  Checkout.vue │ Payment.vue │ MyOrders.vue │ OrderDetail.vue   │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                      后端 API (Go + Gin)                         │
├──────────────────┬───────────────────┬──────────────────────────┤
│   订单服务        │    支付服务        │      订单仓储            │
│  OrderService    │  PaymentService   │   OrderRepository        │
├──────────────────┴───────────────────┴──────────────────────────┤
│                     Stripe SDK                                   │
└────────────────────────────┬────────────────────────────────────┘
                             │
              ┌──────────────┴──────────────┐
              ▼                              ▼
     ┌─────────────────┐           ┌─────────────────┐
     │   Stripe API    │           │   MySQL 数据库   │
     │ (PaymentIntent) │           │   (订单数据)     │
     └─────────────────┘           └─────────────────┘
```

## 2. 订单状态机设计

```
                              ┌─────────────┐
                              │   待支付    │ (pending)
                              │   PENDING   │
                              └──────┬──────┘
                                     │ 用户提交订单
                                     ▼
                              ┌─────────────┐
                    ┌─────────│   支付中    │─────────┐
                    │         │ PROCESSING │         │
                    │         └──────┬──────┘         │
                    │                │ 支付成功回调    │
                    │                ▼                │
           ┌────────┴────────┐  ┌─────────────┐      │
           │    已取消       │  │   已支付    │──────┘
           │    CANCELLED   │  │   PAID      │  支付失败
           └────────────────┘  └──────┬──────┘
                                      │ 订单完成
                                      ▼
                              ┌─────────────┐
                              │   已完成    │
                              │  COMPLETED  │
                              └─────────────┘

┌────────────────────────────────────────────────────────────┐
│                    秒杀订单状态扩展                          │
├────────────────────────────────────────────────────────────┤
│                              ┌─────────────┐                │
│                              │   待支付    │                │
│                              └──────┬──────┘                │
│                                     │                       │
│                              支付超时                       │
│                                     │                       │
│                                     ▼                       │
│                              ┌─────────────┐                │
│                              │  已取消-超时│                │
│                              │ CANCELLED_ │                │
│                              │   TIMEOUT  │                │
│                              └─────────────┘                │
└────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────┐
│                    团购订单状态扩展                          │
├────────────────────────────────────────────────────────────┤
│                              ┌─────────────┐                │
│                              │   拼团中    │ (pending)
│                              │   GROUPING │                │
│                              └──────┬──────┘                │
│                                     │                       │
│                    ┌────────────────┼────────────────┐     │
│                    ▼                                   │     │
│            ┌─────────────┐                        │     │
│            │  已成团     │                        │     │
│            │   GROUPED  │                        │     │
│            └──────┬──────┘                        │     │
│                   │ 成团失败                        │     │
│                   ▼                                │     │
│           ┌─────────────┐                          │     │
│           │  已取消-    │◄─────────────────────────┘     │
│           │   拼团失败  │                                │
│           │ CANCELLED_ │                                │
│           │  NOGROUP   │                                │
│           └─────────────┘                                │
└────────────────────────────────────────────────────────────┘
```

## 3. 核心业务流程

### 3.1 下单流程 (Create Order)

```
用户点击"提交订单"
        │
        ▼
┌─────────────────┐
│  验证购物车数据  │ ← 检查商品有效性、库存
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  创建订单(事务)  │
├─────────────────┤
│ 1. 生成订单号    │
│ 2. 创建订单记录  │
│ 3. 扣减库存      │ ← 秒杀场景：Redis 原子扣减
│ 4. 保存商品快照  │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 返回订单信息     │ → 跳转至支付页面
└─────────────────┘
```

### 3.2 支付流程 (Payment Flow)

```
用户确认支付
      │
      ▼
┌─────────────────────┐
│  前端调用 /create-intent │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  后端调用 Stripe    │
│  CreatePaymentIntent│
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  返回 client_secret │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  Stripe Elements    │ ← 前端渲染支付组件
│  收集信用卡信息      │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  Stripe 确认支付     │
└──────────┬──────────┘
           │
           ▼
    ┌──────┴──────┐
    ▼             ▼
  成功           失败
    │             │
    ▼             ▼
┌─────────┐  ┌─────────┐
│ webhook │  │ 返回    │
│ 通知    │  │ 错误页  │
└────┬────┘  └─────────┘
     │
     ▼
┌──────────────┐
│ 更新订单状态  │
│ PAID → COMPLETED │
└──────────────┘
```

### 3.3 Webhook 处理流程

```
Stripe 服务器
      │
      POST /api/payment/webhook
      │
      ▼
┌─────────────────────┐
│  验证 Stripe 签名    │ ← X-Signature 头验证
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  解析事件类型        │
│ (payment_intent.succeeded)
└──────────┬──────────┘
           │
           ▼
    ┌──────┴──────┐
    ▼             ▼
  成功事件       其他事件
    │             │
    ▼             ▼
┌─────────┐  ┌─────────┐
│ 更新    │  │ 记录    │
│ 订单状态│  │ 日志    │
└────┬────┘  └─────────┘
     │
     ▼
┌──────────────┐
│ 返回 200 OK  │
│ Stripe       │
└──────────────┘
```

## 4. 安全性设计

### 4.1 Stripe 密钥管理
```
环境变量配置:
STRIPE_SECRET_KEY=sk_test_xxxxx  ← 后端使用
STRIPE_WEBHOOK_SECRET=whsec_xxxxx ← 用于验证 webhook

禁止:
- 在前端代码中硬编码 Stripe 密钥
- 将密钥提交到版本控制系统
```

### 4.2 Webhook 签名验证
```go
func verifyStripeSignature(payload []byte, signature string, webhookSecret string) error {
    event, err := stripe.ConstructEvent(payload, signature, webhookSecret)
    if err != nil {
        return fmt.Errorf("signature verification failed: %w", err)
    }
    return nil
}
```

### 4.3 订单创建幂等性
```
使用 Idempotency-Key 头:
- 客户端在请求时提供唯一键
- 服务端记录处理过的键
- 重复请求直接返回已有结果
```

## 5. 数据库设计要点

### 5.1 订单表 (orders)
```sql
CREATE TABLE orders (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_no VARCHAR(32) UNIQUE NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,  -- PENDING, PROCESSING, PAID, COMPLETED, CANCELLED, CANCELLED_TIMEOUT, GROUPING, GROUPED, CANCELLED_NOGROUP
    total_amount DECIMAL(10,2) NOT NULL,
    original_amount DECIMAL(10,2),
    discount_amount DECIMAL(10,2) DEFAULT 0,
    payment_intent_id VARCHAR(128),
    stripe_charge_id VARCHAR(128),
    shipping_address JSON,
    note TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    paid_at TIMESTAMP NULL,
    completed_at TIMESTAMP NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### 5.2 订单商品快照表 (order_items)
```sql
CREATE TABLE order_items (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_id BIGINT NOT NULL,
    product_id INT NOT NULL,
    product_name JSON NOT NULL,  -- 多语言名称快照
    quantity INT NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL,
    total_price DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 6. 库存处理策略

### 6.1 普通商品
- 下单时检查库存
- 库存充足才创建订单

### 6.2 秒杀商品
- 使用 Redis 预扣减库存
- 订单超时未支付自动释放库存
- 使用 Redis INCR/DECR 原子操作

### 6.3 团购商品
- 成团前不下单
- 支付后创建正式订单
