# Change: Sprint 4 - 运营后台、拼团与用户触达功能

## Why

项目已完成用户系统和基础订单支付功能（Sprint 2-3），需要赋予系统运营能力以支持业务增长：
1. 商家需要独立管理后台进行商品、活动、订单管理
2. 拼团裂变功能可显著降低获客成本并提高转化率
3. 推送通知实现用户触达，提升复购和拼团参与度
4. 优惠券系统作为促销工具，支持多种营销场景

## What Changes

### 1. 管理后台 API (Admin API)
- 新增独立的 `/api/admin/` 路由组，使用独立的 JWT 认证中间件
- 管理员登录、认证、权限验证
- 商品管理：CRUD + 秒杀/团购活动设置
- 订单管理：列表查询、状态筛选、详情查看
- 优惠券管理：创建、列表、统计

### 2. 拼团功能 (Group Buy)
- 新增拼团数据模型：拼团活动、参团记录、分享码
- 拼团状态机：待支付 → 开团中 → 成团/失败
- 创建拼团：从订单创建，与普通订单联动
- 加入拼团：通过分享码加入，防止重复参团
- 超时处理：定时任务扫描超时未成团拼团，触发退款
- 分享机制：生成唯一 8 位分享码和分享链接

### 3. 推送通知 (Web Push)
- 前端：请求通知权限，订阅管理
- 后端：存储订阅信息，发送推送 API
- 通知类型：订单状态更新、拼团进度、秒杀提醒

### 4. 优惠券系统 (Coupons)
- 优惠券模型：折扣类型（金额/百分比）、有效期、使用门槛
- 优惠券创建：管理员创建活动
- 优惠券核销：下单时验证和使用
- 多语言通知模板

## Impact

- **Affected specs**: user-auth, order-api, payment-api
- **New specs**: admin-api, group-buy, web-push, coupons
- **Affected code**:
  - `backend/internal/handler/admin.go` (new)
  - `backend/internal/handler/groupbuy.go` (new)
  - `backend/internal/handler/notification.go` (new)
  - `backend/internal/model/groupbuy.go` (new)
  - `backend/internal/model/coupon.go` (new)
  - `backend/internal/model/push_subscription.go` (new)
  - `frontend/src/views/admin/` (new directory)
- **Breaking changes**: 无向后不兼容变更
