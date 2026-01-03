## Context
Sprint 1 完成了 PWA 基础框架（Sprint 1 已归档为 2025-12-27-setup-pwa-foundation）。本 Sprint 需要在已有框架上添加用户系统和购物车功能。

## Goals / Non-Goals
### Goals
- 实现用户邮箱/密码注册与登录
- 保护购物车等需要登录的页面
- 实现商品详情展示（多语言、秒杀倒计时）
- 实现购物车核心功能（增删改查）

### Non-Goals
- 不实现订单创建与支付（Sprint 3）
- 不实现第三方社交登录（Google/WeChat）
- 不实现复杂的促销规则引擎

## Decisions
### 1. 用户认证方案
- **技术**: JWT (JSON Web Token)
- **密码加密**: bcrypt (cost=12)
- **令牌存储**: httpOnly cookie（更安全）或 localStorage（简单）
- **令牌刷新**: 访问令牌 15min 过期，刷新令牌 7天

### 2. 用户认证 API 设计
```go
// POST /api/auth/register
Request:
{
  "email": "user@example.com",
  "password": "securePassword123",
  "name": "用户名"
}
Response:
{
  "code": 0,
  "data": {
    "token": "eyJhbG...",
    "user": { "id": 1, "email": "...", "name": "..." }
  }
}

// POST /api/auth/login
Request:
{
  "email": "user@example.com",
  "password": "password123"
}
Response: 同上

// GET /api/auth/me
Headers: Authorization: Bearer <token>
Response: { "id": 1, "email": "...", "name": "..." }
```

### 3. 商品详情 API 设计
```go
// GET /api/product/:id
Response:
{
  "code": 0,
  "data": {
    "id": 1,
    "name": { "zh": "...", "de": "...", "en": "..." },
    "description": { "zh": "...", "de": "...", "en": "..." },
    "original_price": 12.99,
    "seckill_price": 9.99,
    "stock_status": "available",
    "activity_type": "seckill",
    "activity_end_time": "2025-12-28T20:00:00Z",
    "stock": 100,
    "images": ["/images/sushi-1.jpg"]
  }
}
```

### 4. Redis 购物车数据模型
```redis
# 临时游客购物车
cart:temp:{temp_id} -> Hash {
  product_id: quantity,
  product_id: quantity
}

# 登录用户购物车
cart:user:{user_id} -> Hash {
  product_id: quantity,
  product_id: quantity
}

# 过期时间: 7天
EXPIRE cart:temp:{temp_id} 604800
EXPIRE cart:user:{user_id} 604800
```

### 5. 前端状态管理
```typescript
// useUserStore (Pinia)
- state: user, token, isLoggedIn
- actions: login(email, password), register(data), logout()
- persist: localStorage

// useCartStore (Pinia)
- state: items: [{ productId, quantity, product }]
- actions: addToCart(product), updateQuantity(id, qty), remove(id), mergeFromTemp()
- persist: localStorage + 后端同步
```

### 6. 路由守卫
```typescript
router.beforeEach((to, from, next) => {
  const publicPages = ['/', '/menu', '/login', '/register', '/product/:id']
  const authRequired = !publicPages.includes(to.path)
  const { isLoggedIn } = useUserStore()

  if (authRequired && !isLoggedIn) {
    next('/login')
  } else {
    next()
  }
})
```

### 7. GDPR 合规
- 注册表单必须包含隐私政策同意复选框
- 默认不勾选
- 同意后才能提交注册

## Risks / Trade-offs
- **风险**: JWT 令牌泄露 → Mitigation: 使用短过期时间 + httpOnly cookie
- **风险**: 购物车合并冲突 → Mitigation: 合并时数量累加，后到为准
- **风险**: 前后端时间不同步 → Mitigation: 倒计时使用服务器时间

## Migration Plan
- 新增 user 表（PostgreSQL）
- 新增 Redis 键模式
- 迁移现有商品数据添加多语言字段
