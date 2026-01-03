# Proposal: Payment Methods Management System

## Summary
Add a payment methods management system in the admin dashboard that allows administrators to enable/disable payment options (PayPal, Cash, Credit Card, etc.) and control which payment methods are available to customers during checkout.

## Why
Currently, payment methods are hardcoded in the application:
- Cannot dynamically toggle payment methods
- No admin interface to manage payment options
- Difficult to add new payment methods
- Customer-facing checkout always shows all payment options regardless of business needs

## What
Create a flexible payment methods management system with:

### Core Features
1. **Admin Payment Methods Page**
   - List all available payment methods
   - Enable/disable payment methods with a toggle
   - Set display order for customer checkout
   - Configure payment method names (multi-language support)

2. **API for Payment Methods**
   - Admin CRUD API for payment methods
   - Public API to get enabled payment methods for checkout

3. **Security**
   - Sensitive credentials (API keys) remain in environment variables
   - Database only stores non-sensitive configuration
   - Payment processing validates payment method is enabled before execution

### Implementation Scope
- **Database**: Add `payment_methods` table
- **Backend**: Add repository, handler, and routes for payment methods management
- **Frontend**: Add admin page and update checkout flow

### Out of Scope (for this change)
- Actual payment processing logic (already exists)
- Payment method-specific configuration in database (credentials remain in env vars)
- Multi-currency support

## What Changes
- Add `payment_methods` table to database schema
- Add admin API endpoints for CRUD operations on payment methods
- Add public API endpoint to get enabled payment methods for checkout
- Add admin frontend page to manage payment methods
- Update checkout flow to only show enabled payment methods
- Modify payment initialization to validate payment method is enabled

## User Stories
1. As an admin, I want to enable/disable PayPal so customers can or cannot pay with PayPal
2. As an admin, I want to see which payment methods are available to customers
3. As an admin, I want to reorder payment methods to prioritize preferred options
4. As a customer, I only see payment methods that the admin has enabled

## Technical Notes
- Payment methods types: `cash`, `paypal`, `wechat`, `alipay`, `stripe`, `visa`, `mastercard`
- Each payment type maps to existing payment handler logic
- Environment variables still required for API credentials (e.g., `PAYPAL_CLIENT_ID`)

## Relationship to Existing Work
- Extends `implement-order-payment` change
- Complements existing payment handlers in `backend/internal/handler/payment.go`
- Reuses admin layout patterns from `AdminCouponsView.vue`
