# Change: Sprint 2 - 用户系统与核心购物流程

## Why
在 Sprint 1 完成的 PWA 基础骨架之上，需要建立用户认证系统、商品详情展示和购物车功能，形成从"浏览"到"准备下单"的完整用户体验闭环。

## What Changes
- **用户认证系统**: 实现邮箱/密码注册、登录、JWT 令牌管理、登录状态保持
- **商品详情页**: 动态路由 `/product/:id`，展示多语言描述、价格、秒杀倒计时
- **购物车功能**: 商品增删改查、数量调整、实时总价计算、游客/用户购物车合并
- **路由守卫**: 保护购物车等需要登录的页面

## Impact
- Affected Specs:
  - `user-auth`: 用户认证规范
  - `product-detail`: 商品详情规范
  - `shopping-cart`: 购物车规范
- Affected Code:
  - `frontend/src/views/`: Login.vue, Register.vue, ProductDetail.vue, ShoppingCart.vue
  - `frontend/src/stores/`: useUserStore, useCartStore
  - `backend/internal/handler/`: auth handlers
  - `backend/internal/model/`: user model
- Dependencies:
  - Redis（购物车数据存储）
  - JWT 令牌（用户认证）

## Timeline
- Sprint 1: PWA 基础骨架 ✅ 已完成
- Sprint 2: 用户系统与核心购物流程 ← 当前
- Sprint 3（预览）: 订单创建与支付集成
