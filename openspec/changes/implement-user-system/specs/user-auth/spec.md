## ADDED Requirements
### Requirement: User Registration
The system SHALL allow users to register with email, password, and name.

#### Scenario: Successful registration
- **WHEN** user submits valid email, password (min 8 chars), and name
- **THEN** system creates user account, returns JWT token
- **AND** user is automatically logged in

#### Scenario: Registration with duplicate email
- **WHEN** user submits an email that already exists
- **THEN** system returns error "email already registered"

#### Scenario: Registration with weak password
- **WHEN** user submits password shorter than 8 characters
- **THEN** system returns validation error

### Requirement: User Login
The system SHALL authenticate users with email and password.

#### Scenario: Successful login
- **WHEN** user submits correct email and password
- **THEN** system returns JWT access token and user info
- **AND** user session is created

#### Scenario: Login with invalid credentials
- **WHEN** user submits wrong password
- **THEN** system returns error "invalid credentials"

#### Scenario: Login with non-existent email
- **WHEN** user submits email that doesn't exist
- **THEN** system returns error "user not found"

### Requirement: Authentication Token Management
The system SHALL manage JWT tokens for authenticated users.

#### Scenario: Token included in API requests
- **WHEN** authenticated user makes API request
- **THEN** request includes Authorization header with Bearer token
- **AND** server validates token before processing request

#### Scenario: Token expiration
- **WHEN** access token expires (15 minutes)
- **THEN** subsequent API requests return 401 Unauthorized
- **AND** user is redirected to login page

### Requirement: Protected Routes
The system SHALL restrict access to protected routes for unauthenticated users.

#### Scenario: Access protected page without login
- **WHEN** unauthenticated user navigates to /cart
- **THEN** system redirects user to /login
- **AND** preserves original destination

#### Scenario: Access protected page while logged in
- **WHEN** authenticated user navigates to /cart
- **THEN** user can access the page normally
