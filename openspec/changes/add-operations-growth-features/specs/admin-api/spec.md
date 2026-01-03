## ADDED Requirements

### Requirement: Admin Authentication
The system SHALL provide separate authentication for administrators.

#### Scenario: Admin login success
- **WHEN** valid admin credentials are submitted to `POST /api/admin/login`
- **THEN** return a JWT token with admin role claims
- **AND** the token expiration is 8 hours

#### Scenario: Admin login failure
- **WHEN** invalid credentials are submitted
- **THEN** return 401 Unauthorized with error message

#### Scenario: Admin token validation
- **WHEN** a request is made with Authorization header to admin endpoint
- **THEN** validate the JWT token contains admin role
- **AND** reject requests without valid admin token with 403 Forbidden

### Requirement: Product Management
The system SHALL allow administrators to manage products.

#### Scenario: Create product
- **WHEN** admin submits product data to `POST /api/admin/product`
- **THEN** create the product with provided data
- **AND** return the created product ID

#### Scenario: List products
- **WHEN** admin requests product list via `GET /api/admin/products`
- **THEN** return paginated list of all products
- **AND** support filtering by category and active status

#### Scenario: Update product
- **WHEN** admin submits update data to `PUT /api/admin/product/{id}`
- **THEN** update the product fields
- **AND** support updating activity settings (seckill, group_buy)

#### Scenario: Delete product
- **WHEN** admin requests delete via `DELETE /api/admin/product/{id}`
- **THEN** soft-delete the product (set is_active=false)

### Requirement: Order Management
The system SHALL allow administrators to view and manage orders.

#### Scenario: List orders
- **WHEN** admin requests order list via `GET /api/admin/orders`
- **THEN** return paginated orders with filtering by status, date
- **AND** include customer info and order items

#### Scenario: Get order detail
- **WHEN** admin requests order detail via `GET /api/admin/order/{id}`
- **THEN** return complete order information
- **AND** include payment status and timeline

#### Scenario: Update order status
- **WHEN** admin submits status update to `PUT /api/admin/order/{id}/status`
- **THEN** update order status (PROCESSING → COMPLETED)
- **AND** record status change in audit log

### Requirement: Coupon Management
The system SHALL allow administrators to create and manage coupons.

#### Scenario: Create coupon
- **WHEN** admin submits coupon data to `POST /api/admin/coupon`
- **THEN** create coupon with unique code
- **AND** validate discount type, value, and validity period

#### Scenario: List coupons
- **WHEN** admin requests coupon list via `GET /api/admin/coupons`
- **THEN** return coupons with usage statistics
- **AND** support filtering by active status

#### Scenario: Deactivate coupon
- **WHEN** admin requests deactivation via `PUT /api/admin/coupon/{id}/deactivate`
- **THEN** set coupon is_active=false
- **AND** prevent further usage
