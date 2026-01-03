# Tasks: Payment Methods Management System

## Phase 1: Database & Backend Foundation

### Task 1.1: Create Database Migration Script
- [ ] Add `payment_methods` table to `schema_postgres.sql`
- [ ] Table columns: `id`, `payment_type`, `name` (JSON), `icon`, `description`, `display_order`, `is_enabled`, `created_at`, `updated_at`
- [ ] Create migration script to seed default payment methods (cash, paypal)

### Task 1.2: Create PaymentMethod Model
- [ ] Create `backend/internal/model/payment_method.go`
- [ ] Define `PaymentMethod` struct
- [ ] Define `PaymentMethodRequest` for admin API

### Task 1.3: Create PaymentMethod Repository
- [ ] Create `backend/internal/repository/payment_method.go`
- [ ] Implement `List()` - get all payment methods
- [ ] Implement `GetByID()` - get single payment method
- [ ] Implement `GetEnabled()` - get only enabled payment methods
- [ ] Implement `Create()` - add new payment method
- [ ] Implement `Update()` - update payment method
- [ ] Implement `ToggleEnabled()` - enable/disable payment method
- [ ] Implement `Delete()` - remove payment method
- [ ] Implement `Reorder()` - update display order

### Task 1.4: Create PaymentMethod Handler
- [ ] Create `backend/internal/handler/payment_method.go`
- [ ] Implement `List()` - GET /api/admin/payment-methods
- [ ] Implement `Get()` - GET /api/admin/payment-methods/:id
- [ ] Implement `Create()` - POST /api/admin/payment-methods
- [ ] Implement `Update()` - PUT /api/admin/payment-methods/:id
- [ ] Implement `Toggle()` - PATCH /api/admin/payment-methods/:id/toggle
- [ ] Implement `Delete()` - DELETE /api/admin/payment-methods/:id
- [ ] Implement `Reorder()` - PUT /api/admin/payment-methods/reorder
- [ ] Implement `GetPublicMethods()` - GET /api/payment/methods (for checkout)

### Task 1.5: Register Routes in main.go
- [ ] Add admin routes for payment methods CRUD
- [ ] Add public route for checkout payment methods

### Task 1.6: Integrate with Payment Handler
- [ ] Modify `payment.go` `Initialize()` to validate payment method is enabled
- [ ] Add error response when payment method is disabled

---

## Phase 2: Frontend Admin Interface

### Task 2.1: Create Admin Payment Methods View
- [ ] Create `frontend/src/views/admin/AdminPaymentMethodsView.vue`
- [ ] Implement table listing all payment methods
- [ ] Implement enable/disable toggle switch
- [ ] Implement display order controls (up/down arrows)
- [ ] Implement add/edit modal form
- [ ] Implement delete confirmation dialog

### Task 2.2: Add Route to Router
- [ ] Add route `/admin/payment-methods` in `router/index.ts`
- [ ] Add navigation link in admin sidebar

### Task 2.3: Add i18n Translations
- [ ] Add payment method labels in `locales/de.json`
- [ ] Add payment method labels in `locales/en.json`
- [ ] Add payment method labels in `locales/zh.json`

---

## Phase 3: Frontend Checkout Integration

### Task 3.1: Update Payment Service
- [ ] Create/extend `frontend/src/services/payment.ts`
- [ ] Add `getPaymentMethods()` API call

### Task 3.2: Update PaymentView.vue
- [ ] Fetch available payment methods from API on mount
- [ ] Filter payment options to only show enabled ones
- [ ] Handle empty state (no payment methods enabled)
- [ ] Update payment method selection logic

### Task 3.3: Update CheckoutView.vue (Optional)
- [ ] Optionally filter payment method dropdown to available methods

---

## Phase 4: Testing & Validation

### Task 4.1: Backend Unit Tests
- [ ] Test repository CRUD operations
- [ ] Test handler validation
- [ ] Test payment method toggle functionality

### Task 4.2: Frontend Type Check
- [ ] Run `npm run build` to verify no type errors

### Task 4.3: Manual Testing
- [ ] Test admin can enable/disable payment methods
- [ ] Test customer sees only enabled payment methods
- [ ] Test disabled payment method returns error during checkout
- [ ] Test display order is respected in checkout

---

## Dependencies
- Task 1.1 must complete before Task 1.3
- Task 1.4 must complete before Task 2.1
- Task 2.1 must complete before Task 3.2
- Task 3.1 must complete before Task 3.2

## Parallelizable Work
- Task 1.2 (Model) can be done in parallel with Task 1.3 (Repository)
- Task 2.1 (Admin View) can be done in parallel with Task 2.2 (Route)
- Task 3.2 (PaymentView) can be done in parallel with Task 3.3 (CheckoutView)
