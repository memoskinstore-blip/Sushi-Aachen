# Payment API Specification

## Purpose
Define the RESTful API endpoints for payment processing, supporting Stripe, PayPal, and Cash payment methods.

## ADDED Requirements

### Requirement: Supported Payment Methods
The system SHALL support the following payment methods:

| Method | Type | Description | Use Case |
|--------|------|-------------|----------|
| `stripe` | Online | Credit/Debit card via Stripe | Standard online payment |
| `paypal` | Online | PayPal payment | Customers with PayPal accounts |
| `cash` | Offline | Cash payment at pickup | Pickup orders, pay at counter |

### Requirement: Initialize Payment Endpoint
The system SHALL provide an endpoint to initialize a payment for an order.

#### Scenario: Initialize Stripe payment
- **WHEN** authenticated client sends POST request to `/api/payment/initialize`
- **AND** the request contains valid order_id and payment_method="stripe"
- **AND** the order is in PENDING status
- **THEN** the server SHALL create a Stripe PaymentIntent
- **AND** the server SHALL return the client_secret for frontend use
- **AND** the server SHALL update the order with payment_intent_id

#### Scenario: Initialize PayPal payment
- **WHEN** authenticated client sends POST request to `/api/payment/initialize`
- **AND** the request contains valid order_id and payment_method="paypal"
- **AND** the order is in PENDING status
- **THEN** the server SHALL create a PayPal order
- **AND** the server SHALL return the PayPal approval URL
- **AND** the server SHALL update the order with paypal_order_id

#### Scenario: Initialize Cash payment
- **WHEN** authenticated client sends POST request to `/api/payment/initialize`
- **AND** the request contains valid order_id and payment_method="cash"
- **AND** the order is in PENDING status
- **THEN** the server SHALL update the order payment_method to "cash"
- **AND** the server SHALL update the order status to "PROCESSING" (ready for pickup)
- **AND** the server SHALL return the pickup confirmation

#### Scenario: Initialize payment for already paid order
- **WHEN** client sends POST request to `/api/payment/initialize`
- **AND** the order is already PAID
- **THEN** the server SHALL return HTTP 400
- **AND** the response SHALL contain error code 4003 (ORDER_ALREADY_PAID)

### Requirement: Initialize Payment Request Structure
```json
{
  "order_id": "number",
  "payment_method": "string", // "stripe", "paypal", "cash"
  "currency": "string" // Optional, defaults to "eur"
}
```

### Requirement: Initialize Payment Response Structure
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "order_id": "number",
    "order_no": "string",
    "payment_method": "string",
    // For Stripe:
    "client_secret": "string",
    "payment_intent_id": "string",
    // For PayPal:
    "approval_url": "string",
    "paypal_order_id": "string",
    // For Cash:
    "pickup_info": {
      "store_address": "string",
      "pickup_code": "string"
    },
    "expires_at": "string" // ISO 8601, 10 minutes from now
  }
}
```

### Requirement: Confirm Payment Endpoint
The system SHALL provide an endpoint to confirm payment completion (for PayPal and Cash).

#### Scenario: Confirm PayPal payment
- **WHEN** client sends POST request to `/api/payment/confirm`
- **AND** the request contains valid order_id and PayPal order ID
- **AND** the order is in PENDING status
- **THEN** the server SHALL verify payment with PayPal
- **AND** on success, the server SHALL update the order status to PAID
- **AND** the server SHALL trigger invoice generation

#### Scenario: Confirm Cash payment at pickup
- **WHEN** store staff confirms cash payment via admin panel
- **AND** the order has payment_method="cash"
- **THEN** the server SHALL update the order status to PAID
- **AND** the server SHALL generate the invoice
- **AND** the server SHALL trigger order completion workflow

### Requirement: Stripe Webhook Endpoint
The system SHALL provide a secure endpoint to receive Stripe webhook events.

#### Scenario: Receive successful payment webhook
- **WHEN** Stripe sends POST request to `/api/payment/webhook`
- **AND** the event type is `payment_intent.succeeded`
- **AND** the webhook signature is valid
- **THEN** the server SHALL update the order status to PAID
- **AND** the server SHALL record the payment transaction ID
- **AND** the server SHALL return HTTP 200

#### Scenario: Receive failed payment webhook
- **WHEN** Stripe sends POST request to `/api/payment/webhook`
- **AND** the event type is `payment_intent.payment_failed`
- **AND** the webhook signature is valid
- **THEN** the server SHALL update the order status to PENDING
- **AND** the server SHALL record the failure reason
- **AND** the server SHALL return HTTP 200

#### Scenario: Receive webhook with invalid signature
- **WHEN** Stripe sends POST request to `/api/payment/webhook`
- **AND** the webhook signature is invalid
- **THEN** the server SHALL return HTTP 400
- **AND** the server SHALL NOT process the event
- **AND** the server SHALL log the security warning

### Requirement: Webhook Event Types
The system SHALL handle the following Stripe event types:

| Event Type | Action |
|------------|--------|
| `payment_intent.succeeded` | Update order to PAID status |
| `payment_intent.payment_failed` | Update order, record failure reason |
| `payment_intent.canceled` | Update order to CANCELLED status |
| `charge.refunded` | Update order status, record refund |

### Requirement: Webhook Security
The webhook endpoint SHALL implement signature verification.

#### Scenario: Verify webhook signature
- **WHEN** webhook request is received
- **THEN** the server SHALL verify the `Stripe-Signature` header
- **AND** the server SHALL use `STRIPE_WEBHOOK_SECRET` for verification
- **AND** the server SHALL reject requests with invalid signatures
- **AND** the server SHALL log all webhook attempts

### Requirement: Webhook Response Structure
Stripe webhooks expect a simple response:
- **ON SUCCESS**: HTTP 200 with empty body
- **ON ERROR**: HTTP 400 with error message

### Requirement: Environment Variables
The system SHALL use environment variables for payment configuration:

| Variable | Purpose | Required | Example |
|----------|---------|----------|---------|
| `STRIPE_SECRET_KEY` | Backend Stripe API calls | Yes | `sk_test_...` |
| `STRIPE_WEBHOOK_SECRET` | Webhook signature verification | Yes | `whsec_...` |
| `STRIPE_PUBLISHABLE_KEY` | Frontend Stripe.js | Yes | `pk_test_...` |
| `PAYPAL_CLIENT_ID` | PayPal API client ID | Yes | `sb client id` |
| `PAYPAL_CLIENT_SECRET` | PayPal API client secret | Yes | `sb secret` |
| `PAYPAL_MODE` | PayPal mode (sandbox/live) | Yes | `sandbox` |

### Requirement: Payment Timeout
The system SHALL enforce a 10-minute payment timeout for online payments.

#### Scenario: Payment expires after 10 minutes
- **WHEN** an order is in PENDING status
- **AND** 10 minutes have passed since creation
- **AND** the payment method is "stripe" or "paypal"
- **THEN** the server SHALL update the order status to CANCELLED_TIMEOUT
- **AND** the server SHALL restore product stock
- **AND** the server SHALL trigger stock restoration notification

#### Scenario: Cash orders don't expire
- **WHEN** an order has payment_method="cash"
- **THEN** the order SHALL NOT be automatically cancelled
- **AND** the order remains in PROCESSING status until paid at pickup

### Requirement: Payment Currency
The system SHALL support EUR as the primary payment currency.

- **DEFAULT CURRENCY**: EUR (€)
- **MINIMUM AMOUNT**: 0.50 EUR
- **MAXIMUM AMOUNT**: 999,999.99 EUR

### Requirement: Refund Processing
The system SHALL support refund processing for paid orders.

#### Scenario: Process refund
- **WHEN** admin requests refund for a PAID or COMPLETED order
- **THEN** the server SHALL call the appropriate payment provider API
- **AND** on success, the server SHALL update the order status to REFUNDED
- **AND** the server SHALL record the refund transaction ID
- **AND** the server SHALL generate a refund invoice

## MODIFIED Requirements

### Requirement: CORS Configuration for Payment Providers
The CORS configuration SHALL be updated to allow payment provider CDN origins.

- **MODIFIED**: Add `https://js.stripe.com` to allowed origins
- **MODIFIED**: Add `https://www.paypal.com` to allowed origins
- **MODIFIED**: Add `https://api.stripe.com` to allowed methods if needed

### Requirement: Invoice Generation Trigger
The invoice generation SHALL be triggered upon payment confirmation.

- **MODIFIED**: Invoice generation is triggered after:
  - Stripe webhook `payment_intent.succeeded` event
  - PayPal payment confirmation
  - Cash payment confirmation by staff