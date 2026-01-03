## ADDED Requirements

### Requirement: Coupon Creation
The system SHALL allow administrators to create coupons.

#### Scenario: Create percentage discount coupon
- **WHEN** admin creates coupon with type=PERCENTAGE and value=20
- **THEN** coupon provides 20% discount
- **AND** validate value is between 1-100

#### Scenario: Create fixed amount coupon
- **WHEN** admin creates coupon with type=FIXED and value=5.00
- **THEN** coupon provides 5 EUR discount
- **AND** validate value is positive

#### Scenario: Create coupon with conditions
- **WHEN** admin sets min_order_amount=20.00
- **THEN** coupon only applies when order >= 20 EUR
- **AND** validate min_order_amount is positive

#### Scenario: Create time-limited coupon
- **WHEN** admin sets valid_from and valid_until
- **THEN** coupon only works within that period
- **AND** auto-expire after valid_until

#### Scenario: Create limited usage coupon
- **WHEN** admin sets max_usage=100
- **THEN** coupon can only be used 100 times
- **AND** auto-deactivate when current_usage reaches max

### Requirement: Coupon Validation
The system SHALL validate coupons during checkout.

#### Scenario: Validate valid coupon
- **WHEN** user submits coupon code `SAVE20` during checkout
- **AND** coupon is active, within validity, and user hasn't used it
- **THEN** return discount amount
- **AND** apply discount to order total

#### Scenario: Validate expired coupon
- **WHEN** user submits expired coupon code
- **THEN** return error: "Coupon has expired"

#### Scenario: Validate usage limit reached
- **WHEN** user submits coupon that reached max usage
- **THEN** return error: "Coupon usage limit reached"

#### Scenario: Validate minimum order not met
- **WHEN** user submits coupon with min_order_amount=20 but cart total=15
- **THEN** return error: "Minimum order amount not met"

#### Scenario: Validate already used
- **WHEN** user submits coupon they already used
- **THEN** return error: "You have already used this coupon"

### Requirement: Coupon Application
The system SHALL apply coupons to orders.

#### Scenario: Apply discount to order
- **WHEN** user confirms order with valid coupon
- **THEN** calculate discounted total
- **AND** record coupon usage linked to order
- **AND** increment coupon current_usage

#### Scenario: Prevent coupon reuse
- **WHEN** same coupon is used in multiple orders by same user
- **THEN** reject duplicate usage
- **AND** enforce one-time-per-user limit

#### Scenario: Refund with coupon
- **WHEN** order with coupon is refunded
- **THEN** decrement coupon current_usage
- **AND** restore user's ability to use coupon (if per-user limit)

### Requirement: Coupon Listing
The system SHALL provide coupon information to users.

#### Scenario: List available coupons
- **WHEN** user views checkout page
- **THEN** show list of valid coupons they can use
- **AND** exclude coupons already used

#### Scenario: List user coupon history
- **WHEN** user views their coupon history
- **THEN** show all coupons with usage status
- **AND** indicate which are used, expired, or available
