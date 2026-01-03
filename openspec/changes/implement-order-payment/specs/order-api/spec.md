# Order API Specification

## Purpose
Define the RESTful API endpoints for order creation, retrieval, and management to support the complete e-commerce transaction flow with pickup-only model.

## ADDED Requirements

### Requirement: Pickup-Only Model
The system SHALL support only store pickup for order fulfillment.

- **STORE ADDRESS**: "Templergraben 55, 52062 Aachen" (Near University Library)
- **PICKUP HOURS**: 11:00 - 21:00, Monday to Sunday
- **NO DELIVERY**: Delivery services are not supported in Phase 1

### Requirement: Create Order Endpoint
The system SHALL provide an endpoint to create orders from the shopping cart.

#### Scenario: Create order with valid cart
- **WHEN** client sends a POST request to `/api/order` with a valid cart
- **AND** the user is authenticated (valid JWT token)
- **AND** all products have sufficient stock
- **AND** the payment method is specified
- **THEN** the server SHALL create a new order in PENDING status (for online payment) or PROCESSING status (for cash)
- **AND** the server SHALL return the order details with HTTP 201
- **AND** the server SHALL deduct product stock accordingly
- **AND** the server SHALL set payment expiration to 10 minutes from now (for online payment)

#### Scenario: Create order with insufficient stock
- **WHEN** client sends a POST request to `/api/order`
- **AND** one or more products have insufficient stock
- **THEN** the server SHALL return HTTP 400
- **AND** the response SHALL contain error code 4001 (INSUFFICIENT_STOCK)
- **AND** the response SHALL indicate which products are out of stock

#### Scenario: Create order for seckill product with expired activity
- **WHEN** client sends a POST request to `/api/order` for a seckill product
- **AND** the seckill activity has ended
- **THEN** the server SHALL return HTTP 400
- **AND** the response SHALL contain error code 4002 (SECKILL_ENDED)

#### Scenario: Create order without authentication
- **WHEN** client sends a POST request to `/api/order` without JWT token
- **THEN** the server SHALL return HTTP 401
- **AND** the response SHALL contain error code 4010 (UNAUTHORIZED)

#### Scenario: Create order with cash payment
- **WHEN** client sends a POST request to `/api/order` with payment_method="cash"
- **AND** all products have sufficient stock
- **THEN** the server SHALL create a new order in PROCESSING status
- **AND** the server SHALL return the pickup information
- **AND** the order SHALL NOT have a payment expiration

### Requirement: Order Request Structure
The create order endpoint SHALL accept the following request structure:

```json
{
  "cart_items": [
    {
      "product_id": "number",
      "quantity": "number"
    }
  ],
  "payment_method": "string", // "stripe", "paypal", "cash"
  "customer_info": {
    "name": "string",
    "phone": "string",
    "email": "string"
  },
  "note": "string",
  "idempotency_key": "string"
}
```

### Requirement: Pickup Information Structure
For cash orders, the response SHALL include pickup information:

```json
{
  "pickup_info": {
    "store_address": "Templergraben 55, 52062 Aachen",
    "store_name": "亚琛寿司 Sushi Aachen",
    "pickup_code": "string", // Unique code for order lookup
    "pickup_hours": "11:00 - 21:00",
    "estimated_ready_time": "string" // ISO 8601
  }
}
```

### Requirement: Order Response Structure
The create order endpoint SHALL return the following response structure:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "order_id": "number",
    "order_no": "string",
    "status": "string",
    "payment_method": "string",
    "total_amount": "number",
    "item_count": "number",
    "items": [
      {
        "product_id": "number",
        "name": { "zh": "string", "de": "string", "en": "string" },
        "quantity": "number",
        "unit_price": "number",
        "total_price": "number"
      }
    ],
    "payment": {
      "method": "string",
      "status": "string",
      "expires_at": "string|null", // 10 minutes from now for online payment
      "initialize_data": {} // client_secret or approval_url
    },
    "invoice": {
      "invoice_number": "string|null",
      "url": "string|null"
    },
    "created_at": "string",
    "updated_at": "string"
  }
}
```

### Requirement: List Orders Endpoint
The system SHALL provide an endpoint to list user's orders.

#### Scenario: List user orders
- **WHEN** authenticated client sends GET request to `/api/orders`
- **THEN** the server SHALL return a list of orders for the current user
- **AND** orders SHALL be sorted by creation date (newest first)
- **AND** the response SHALL include pagination metadata

#### Scenario: List orders with pagination
- **WHEN** client sends GET request to `/api/orders?page=1&page_size=10`
- **THEN** the server SHALL return at most 10 orders
- **AND** the response SHALL include `total`, `page`, `page_size` fields

### Requirement: List Orders Response Structure
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "orders": [
      {
        "order_id": "number",
        "order_no": "string",
        "status": "string",
        "status_description": "string",
        "payment_method": "string",
        "total_amount": "number",
        "item_count": "number",
        "invoice": {
          "has_invoice": "boolean",
          "invoice_number": "string|null",
          "url": "string|null"
        },
        "created_at": "string",
        "paid_at": "string|null"
      }
    ],
    "pagination": {
      "total": "number",
      "page": "number",
      "page_size": "number",
      "total_pages": "number"
    }
  }
}
```

### Requirement: Get Order Detail Endpoint
The system SHALL provide an endpoint to get order details.

#### Scenario: Get order details
- **WHEN** authenticated client sends GET request to `/api/order/{id}`
- **AND** the order belongs to the current user
- **THEN** the server SHALL return complete order details
- **AND** the response SHALL include all order items with product snapshots
- **AND** the response SHALL include invoice information if available

#### Scenario: Get order that doesn't belong to user
- **WHEN** client sends GET request to `/api/order/{id}` for an order owned by another user
- **THEN** the server SHALL return HTTP 403
- **AND** the response SHALL contain error code 4030 (FORBIDDEN)

### Requirement: Order Detail Response Structure
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "order_id": "number",
    "order_no": "string",
    "status": "string",
    "status_description": "string",
    "total_amount": "number",
    "original_amount": "number",
    "discount_amount": "number",
    "customer_info": {
      "name": "string",
      "phone": "string",
      "email": "string"
    },
    "items": [
      {
        "product_id": "number",
        "name": { "zh": "string", "de": "string", "en": "string" },
        "description": { "zh": "string", "de": "string", "en": "string" },
        "image_url": "string",
        "quantity": "number",
        "unit_price": "number",
        "total_price": "number"
      }
    ],
    "payment": {
      "method": "string",
      "status": "string",
      "transaction_id": "string|null",
      "expires_at": "string|null",
      "paid_at": "string|null"
    },
    "pickup": {
      "store_address": "string",
      "pickup_code": "string",
      "estimated_ready_time": "string",
      "completed_at": "string|null"
    },
    "invoice": {
      "invoice_number": "string",
      "url": "string",
      "generated_at": "string"
    },
    "timeline": [
      {
        "status": "string",
        "timestamp": "string",
        "description": "string"
      }
    ],
    "note": "string|null",
    "created_at": "string",
    "updated_at": "string"
  }
}
```

### Requirement: Order Status Values
The system SHALL support the following order status values:

| Status | en | de | zh | Transition To |
|--------|----|----|----|---------------|
| PENDING | Pending Payment | Ausstehend | 待支付 | PROCESSING, CANCELLED_TIMEOUT |
| PROCESSING | Processing | Wird bearbeitet | 处理中 | PAID, COMPLETED, CANCELLED |
| PAID | Paid | Bezahlt | 已支付 | COMPLETED, CANCELLED |
| COMPLETED | Completed | Abgeschlossen | 已完成 | - |
| CANCELLED | Cancelled | Storniert | 已取消 | - |
| CANCELLED_TIMEOUT | Cancelled (Timeout) | Storniert (Timeout) | 超时取消 | - |
| REFUNDED | Refunded | Zurückerstattet | 已退款 | - |

### Requirement: Payment Expiration
The system SHALL enforce a 10-minute payment timeout for online payments.

#### Scenario: Payment expires after 10 minutes
- **WHEN** an order is in PENDING status
- **AND** 10 minutes have passed since creation
- **AND** the payment method is "stripe" or "paypal"
- **THEN** the server SHALL update the order status to CANCELLED_TIMEOUT
- **AND** the server SHALL restore product stock
- **AND** the server SHALL send notification to user

#### Scenario: Cash orders don't expire
- **WHEN** an order has payment_method="cash"
- **THEN** the order SHALL NOT be automatically cancelled
- **AND** the order remains in PROCESSING status until paid at pickup

### Requirement: Stock Restoration
The system SHALL restore stock when orders are cancelled.

#### Scenario: Restore stock on cancellation
- **WHEN** an order status changes to CANCELLED or CANCELLED_TIMEOUT
- **THEN** the server SHALL restore the stock for all order items
- **AND** the server SHALL emit stock restoration events for seckill tracking

### Requirement: Idempotent Order Creation
The system SHALL support idempotent order creation.

#### Scenario: Retry order creation with same idempotency key
- **WHEN** client sends POST request to `/api/order` with `Idempotency-Key` header
- **AND** a previous request with the same key exists
- **THEN** the server SHALL return the same order result
- **AND** the server SHALL NOT create a duplicate order

### Requirement: Saved Addresses
The system SHALL support saving and retrieving customer information.

#### Scenario: Save customer info for future orders
- **WHEN** client sends POST request to `/api/customer/info`
- **AND** the request contains name, phone, email
- **THEN** the server SHALL save the customer info for the user
- **AND** the server SHALL return success

#### Scenario: Retrieve saved customer info
- **WHEN** authenticated client sends GET request to `/api/customer/info`
- **THEN** the server SHALL return the saved customer info
- **AND** the info SHALL be pre-filled in checkout form

## MODIFIED Requirements

### Requirement: Authentication Middleware Updates
The existing auth middleware SHALL be extended to support order-related routes.

- **MODIFIED**: All `/api/order*` and `/api/customer*` endpoints require authentication
- **MODIFIED**: JWT token validation continues to use Bearer token format