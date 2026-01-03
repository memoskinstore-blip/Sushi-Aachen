# Public Payment Methods API

## ADDED Requirements

### Requirement: API-PUB-PM-001 - Get Available Payment Methods
The system SHALL return a list of enabled payment methods for customer checkout.

#### Scenario: Customer fetches payment methods for checkout
- **WHEN** the customer calls `GET /api/payment/methods`
- **THEN** the system MUST return only payment methods where `is_enabled` is true
- **AND** the system MUST return payment methods sorted by `display_order`

#### Scenario: All payment methods are disabled
- **WHEN** all payment methods are disabled in admin panel
- **AND** the customer calls `GET /api/payment/methods`
- **THEN** the system MUST return an empty `payment_methods` array

---

### Requirement: API-PUB-PM-002 - Validate Payment Method Before Order
The system SHALL validate that a payment method is enabled before processing order.

#### Scenario: Customer creates order with enabled payment method
- **WHEN** the customer calls `POST /api/order` with `payment_method: "paypal"`
- **AND** PayPal is enabled in admin panel
- **THEN** the system MUST create the order successfully
- **AND** the system MUST reject orders with disabled payment methods

#### Scenario: Customer attempts to use disabled payment method
- **WHEN** the customer calls `POST /api/order` with `payment_method: "wechat"`
- **AND** WeChat Pay is disabled in admin panel
- **THEN** the system MUST return 400 Bad Request with error "Payment method is not available"

---

### Requirement: API-PUB-PM-003 - Initialize Payment with Enabled Method
The system SHALL only initialize payment if the payment method is enabled.

#### Scenario: Customer initializes payment with enabled PayPal
- **WHEN** the customer calls `POST /api/payment/initialize` with `payment_method: "paypal"`
- **AND** PayPal is enabled in admin panel
- **THEN** the system MUST return PayPal payment URL
- **AND** the system MUST only initialize payment for enabled payment methods

#### Scenario: Customer attempts to initialize payment with disabled method
- **WHEN** the customer calls `POST /api/payment/initialize` with `payment_method: "stripe"`
- **AND** Stripe is disabled in admin panel
- **THEN** the system MUST return 400 Bad Request with error "Payment method is not available"
