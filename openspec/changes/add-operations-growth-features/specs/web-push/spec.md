## ADDED Requirements

### Requirement: Push Subscription
The system SHALL manage user push notification subscriptions.

#### Scenario: Request notification permission
- **WHEN** user visits settings page
- **THEN** show option to enable notifications
- **AND** request browser notification permission

#### Scenario: Subscribe to push
- **WHEN** user grants permission and submits subscription
- **THEN** save subscription object to database linked to user_id
- **AND** return success confirmation

#### Scenario: Unsubscribe from push
- **WHEN** user disables notifications
- **THEN** remove subscription from database
- **AND** revoke browser push permission

#### Scenario: List user subscriptions
- **WHEN** user views notification settings
- **THEN** show active subscription status

### Requirement: Push Notification Delivery
The system SHALL send push notifications to subscribed users.

#### Scenario: Send order notification
- **WHEN** order status changes (PAID, PROCESSING, READY, COMPLETED)
- **THEN** send push notification to order owner
- **AND** include order number and status message

#### Scenario: Send group buy notification
- **WHEN** group buy reaches SUCCESS or FAILED
- **THEN** send notification to all participants
- **AND** include group buy code and result

#### Scenario: Send promotional notification
- **WHEN** admin triggers promotional push
- **THEN** send to all subscribed users who enabled promotions
- **AND** respect user notification preferences

### Requirement: Notification Templates
The system SHALL support multi-language notification templates.

#### Scenario: Order status templates
- **WHEN** sending order notification
- **THEN** use template based on user's locale:
  - DE: "Bestellung {order_no} ist jetzt {status}"
  - EN: "Order {order_no} is now {status}"
  - ZH: "订单 {order_no} 状态更新：{status}"

#### Scenario: Group buy templates
- **WHEN** sending group buy notification
- **THEN** use template based on user's locale:
  - DE: "Gruppenkauf {code} war {result}!"
  - EN: "Group buy {code} {result}!"
  - ZH: "拼团 {code} {result}！"

### Requirement: Push Configuration
The system SHALL support VAPID keys for Web Push.

#### Scenario: Generate VAPID keys
- **WHEN** server starts with no VAPID keys configured
- **THEN** generate new VAPID key pair
- **AND** store keys securely

#### Scenario: Public key exposure
- **WHEN** client requests push config via `GET /api/push/config`
- **THEN** return VAPID public key (not secret key)
