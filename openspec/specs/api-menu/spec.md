# api-menu Specification

## Purpose
TBD - created by archiving change setup-pwa-foundation. Update Purpose after archive.
## Requirements
### Requirement: Menu API Endpoint
The system SHALL provide a RESTful API endpoint to retrieve the daily menu.

#### Scenario: Client requests menu data
- **WHEN** client sends a GET request to /api/menu
- **THEN** the server SHALL return a JSON response with status code 200
- **AND** the response SHALL contain a "code" field set to 0
- **AND** the response SHALL contain a "data" field with an array of menu items

#### Scenario: Menu item contains multilingual content
- **WHEN** menu data is returned
- **THEN** each menu item SHALL contain a "name" object with translations in zh, de, and en
- **AND** each menu item SHALL contain a "description" object with translations in zh, de, and en

### Requirement: Menu Item Data Structure
The system SHALL return menu items with complete pricing and availability information.

#### Scenario: Menu item includes pricing
- **WHEN** a menu item is returned
- **THEN** it SHALL contain an "original_price" field (number, in EUR)
- **AND** it SHALL contain a "seckill_price" field (number, in EUR, optional)
- **AND** prices SHALL be formatted with two decimal places

#### Scenario: Menu item includes stock status
- **WHEN** a menu item is returned
- **THEN** it SHALL contain a "stock_status" field
- **AND** the value SHALL be one of: "available", "sold_out", "coming_soon"

#### Scenario: Menu item includes image
- **WHEN** a menu item is returned
- **THEN** it SHALL contain an "image_url" field with a relative or absolute URL to the product image

### Requirement: Menu API Response Format
The system SHALL return a consistent API response format.

#### Scenario: Successful response format
- **WHEN** the /api/menu endpoint returns successfully
- **THEN** the response SHALL match the following structure:
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": "number",
      "name": { "zh": "string", "de": "string", "en": "string" },
      "description": { "zh": "string", "de": "string", "en": "string" },
      "original_price": "number",
      "seckill_price": "number|null",
      "stock_status": "string",
      "image_url": "string"
    }
  ]
}
```

### Requirement: Frontend Menu Display
The frontend SHALL display menu items retrieved from the API.

#### Scenario: Menu page displays items as cards
- **WHEN** the menu page is loaded
- **THEN** the application SHALL fetch data from /api/menu
- **AND** each menu item SHALL be displayed as a card component
- **AND** the card SHALL show the item name (in current language)
- **AND** the card SHALL show the original price and seckill price (if available)
- **AND** the card SHALL show a "Coming Soon" or "Seckill" button based on stock status

