## ADDED Requirements

### Requirement: Group Buy Creation
The system SHALL allow users to create group buy activities.

#### Scenario: Create group buy from order
- **WHEN** user selects group buy option during checkout and submits order
- **THEN** create a group buy record with unique 8-character code
- **AND** link the order as initiator's participation
- **AND** set group buy status to PENDING

#### Scenario: Group buy activated after payment
- **WHEN** initiator's payment is confirmed
- **THEN** update group buy status to ACTIVE
- **AND** record the group buy ID on the order

#### Scenario: Generate share code
- **WHEN** group buy is created
- **THEN** generate unique alphanumeric code (8 characters)
- **AND** generate shareable URL: `/group/join/{code}`

### Requirement: Group Buy Joining
The system SHALL allow users to join existing group buy activities.

#### Scenario: Join via share code
- **WHEN** user accesses `/group/join/{code}` and is logged in
- **THEN** display group buy details (product, price, current/required count)
- **AND** allow user to confirm participation

#### Scenario: Join group buy
- **WHEN** user confirms participation via `POST /api/group/join/{code}`
- **THEN** create order for the user
- **AND** create participant record linking user to group buy
- **AND** update group buy current_participant_count

#### Scenario: Prevent duplicate participation
- **WHEN** user already joined the group buy
- **THEN** return error preventing duplicate join

#### Scenario: Group buy full
- **WHEN** participant count reaches target_quantity
- **THEN** update group buy status to SUCCESS
- **AND** confirm all participant orders
- **AND** send notification to all participants

### Requirement: Group Buy Expiration
The system SHALL handle group buy timeout automatically.

#### Scenario: Check expired group buys
- **WHEN** cron job runs every minute
- **THEN** find all ACTIVE group buys with expires_at < now
- **AND** update status to FAILED

#### Scenario: Process failed group buy
- **WHEN** group buy status changes to FAILED
- **THEN** cancel all pending participant orders
- **AND** initiate refund for paid orders
- **AND** notify all participants of failure

### Requirement: Group Buy Query
The system SHALL provide group buy status information.

#### Scenario: Get group buy by code
- **WHEN** request `GET /api/group/{code}`
- **THEN** return group buy details including:
  - Product information
  - Initiator info
  - Current/target participant count
  - Time remaining
  - List of participants

#### Scenario: Get user's group buys
- **WHEN** request `GET /api/group/my` for authenticated user
- **THEN** return list of group buys user participated in
- **AND** include status (PENDING, ACTIVE, SUCCESS, FAILED)
