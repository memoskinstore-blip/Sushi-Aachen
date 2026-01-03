## Context

Sprint 4 需要添加四个核心子系统：管理后台、拼团、推送通知、优惠券。这些功能需要与现有订单和支付系统深度集成，同时保持代码组织清晰。

### 约束条件
- 后端：Go + Gin，保持分层架构
- 前端：Vue 3 + TypeScript，管理后台可使用 Element Plus
- 推送：使用 Web Push 标准（VAPID）
- 拼团：需要处理并发和超时场景

## Goals / Non-Goals

### Goals
1. 提供完整的商家运营能力
2. 实现安全可靠的拼团裂变机制
3. 建立用户触达渠道（推送通知）
4. 支持多种优惠券营销场景

### Non-Goals
- 不实现复杂的营销活动编排（简易版优惠券即可）
- 不实现自动拼团机器人
- 不实现复杂的推送细分（A/B测试等）
- 不实现分销返利系统

## Decisions

### 1. Admin API 隔离方案
- **决策**: 创建独立的 `/api/admin/` 路由组
- **理由**: 明确分离用户和管理员功能，便于权限控制和审计
- **认证**: 独立的 Admin JWT 密钥，管理员账号单独存储

### 2. 拼团数据模型
- **决策**: 拼团活动（GroupBuy）独立于订单（Order）
- **结构**:
  ```
  GroupBuy {
    id, code, product_id, initiator_user_id, 
    target_quantity, current_quantity, 
    status (PENDING/ACTIVE/SUCCESS/FAILED),
    expires_at, created_at
  }
  GroupBuyParticipant {
    id, group_buy_id, user_id, order_id, 
    is_initiator, created_at
  }
  ```
- **理由**: 清晰的状态管理和查询

### 3. 拼团状态机
```
PENDING → ACTIVE → SUCCESS
              → FAILED (超时)
```
- **PENDING**: 开团者创建，等待支付
- **ACTIVE**: 开团者已支付，拼团进行中
- **SUCCESS**: 达到人数要求
- **FAILED**: 超时未成团

### 4. 推送通知架构
- **标准**: Web Push (RFC 8030)
- **VAPID**: 用于标识应用服务器
- **订阅存储**: 数据库表存储 user_id + subscription_object
- **发送方式**: 后台定时任务或事件触发

### 5. 优惠券模型
```
Coupon {
  id, code, type (PERCENTAGE/FIXED), 
  value, min_order_amount, 
  valid_from, valid_until,
  max_usage, current_usage, is_active
}
UserCoupon {
  id, user_id, coupon_id, order_id, used_at
}
```

## Risks / Trade-offs

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| 拼团并发问题 | 两人同时加入导致超员 | 事务锁 + 状态检查 |
| 推送送达率 | Web Push 有延迟 | 同时发送邮件备份 |
| 优惠券被滥用 | 经济损失 | 使用次数限制 + 订单金额门槛 |

## Migration Plan

1. **数据库迁移**: 创建新表（不影响现有表）
2. **API 版本**: 所有新 API 使用 `/api/admin/` 前缀
3. **前端路由**: `/admin/*` 独立入口
4. **回滚**: 新功能独立部署，关闭即可回滚

## Open Questions

- [ ] 管理员账号初始创建方式？（代码植入还是配置）
- [ ] 拼团人数上限？（建议 2-10 人）
- [ ] 推送通知的每日发送上限？
