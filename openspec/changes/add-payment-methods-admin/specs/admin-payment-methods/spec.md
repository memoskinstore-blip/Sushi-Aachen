# Admin Payment Methods API

## ADDED Requirements

### Requirement: API-ADMIN-PM-001 - List Payment Methods
The system SHALL provide an API endpoint for admins to retrieve a list of all payment methods.

#### Scenario: Admin lists all payment methods
- **WHEN** the admin calls `GET /api/admin/payment-methods`
- **THEN** the system MUST return all payment methods sorted by `display_order`
- **AND** the system MUST return only payment methods that exist in the database
- **AND** the system MUST require admin authentication

#### Scenario: Unauthenticated user attempts to list payment methods
- **WHEN** an unauthenticated user calls `GET /api/admin/payment-methods`
- **THEN** the system MUST return 401 Unauthorized

---

### Requirement: API-ADMIN-PM-002 - Get Single Payment Method
The system SHALL provide an API endpoint for admins to retrieve details of a specific payment method.

#### Scenario: Admin gets payment method details
- **WHEN** the admin calls `GET /api/admin/payment-methods/1`
- **THEN** the system MUST return the payment method with the specified ID
- **AND** the system MUST require admin authentication

#### Scenario: Admin requests non-existent payment method
- **WHEN** the admin calls `GET /api/admin/payment-methods/999`
- **THEN** the system MUST return 404 Not Found

---

### Requirement: API-ADMIN-PM-003 - Create Payment Method
The system SHALL provide an API endpoint for admins to add a new payment method.

#### Scenario: Admin creates new payment method
- **WHEN** the admin calls `POST /api/admin/payment-methods` with valid data
- **THEN** the system MUST create a new payment method with the provided data
- **AND** the system MUST return 201 on successful creation
- **AND** the system MUST require admin authentication

#### Scenario: Admin creates payment method with duplicate type
- **WHEN** the admin calls `POST /api/admin/payment-methods` with a `payment_type` that already exists
- **THEN** the system MUST return 400 Bad Request with error "Payment type already exists"

---

### Requirement: API-ADMIN-PM-004 - Update Payment Method
The system SHALL provide an API endpoint for admins to update an existing payment method.

#### Scenario: Admin updates payment method details
- **WHEN** the admin calls `PUT /api/admin/payment-methods/1` with valid data
- **THEN** the system MUST update the payment method with the specified ID
- **AND** the system MUST return 200 on successful update
- **AND** the system MUST return 404 if payment method does not exist
- **AND** the system MUST require admin authentication

---

### Requirement: API-ADMIN-PM-005 - Toggle Payment Method Enabled Status
The system SHALL provide an API endpoint for admins to quickly enable or disable a payment method.

#### Scenario: Admin disables a payment method
- **WHEN** the admin calls `PATCH /api/admin/payment-methods/1/toggle` when it's currently enabled
- **THEN** the system MUST set `is_enabled` to false
- **AND** the system MUST return 200 on successful toggle
- **AND** the system MUST require admin authentication

#### Scenario: Admin enables a payment method
- **WHEN** the admin calls `PATCH /api/admin/payment-methods/1/toggle` when it's currently disabled
- **THEN** the system MUST set `is_enabled` to true
- **AND** the system MUST return 200 on successful toggle
- **AND** the system MUST require admin authentication

---

### Requirement: API-ADMIN-PM-006 - Reorder Payment Methods
The system SHALL provide an API endpoint for admins to change the display order of payment methods.

#### Scenario: Admin reorders payment methods
- **WHEN** the admin calls `PUT /api/admin/payment-methods/reorder` with new order
- **THEN** the system MUST update the display order of all specified payment methods
- **AND** the system MUST return 200 on successful reorder
- **AND** the system MUST require admin authentication

---

### Requirement: API-ADMIN-PM-007 - Delete Payment Method
The system SHALL provide an API endpoint for admins to delete a payment method.

#### Scenario: Admin deletes a payment method
- **WHEN** the admin calls `DELETE /api/admin/payment-methods/1`
- **THEN** the system MUST delete the payment method with the specified ID
- **AND** the system MUST return 200 on successful deletion
- **AND** the system MUST require admin authentication

#### Scenario: Admin attempts to delete payment method with existing orders
- **WHEN** the admin calls `DELETE /api/admin/payment-methods/1` and orders exist using this method
- **THEN** the system MUST return 400 Bad Request with error "Cannot delete payment method with existing orders"
