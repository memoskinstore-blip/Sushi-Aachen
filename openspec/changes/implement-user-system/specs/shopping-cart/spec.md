## ADDED Requirements
### Requirement: Add to Cart
The system SHALL allow users to add products to shopping cart.

#### Scenario: Add available product to cart
- **WHEN** user clicks "Add to Cart" on available product
- **THEN** product is added to shopping cart
- **AND** cart total item count increases by 1

#### Scenario: Add same product again
- **WHEN** user adds product already in cart
- **THEN** product quantity increases by 1
- **AND** price is not duplicated

#### Scenario: Add product when cart is full
- **WHEN** user tries to add product but cart has 20 items
- **THEN** system shows error "Cart is full"
- **AND** prevents adding more items

### Requirement: View Shopping Cart
The system SHALL display shopping cart contents.

#### Scenario: View non-empty cart
- **WHEN** user navigates to /cart with items
- **THEN** system displays list of products
- **AND** shows each product's quantity, unit price, and subtotal
- **AND** displays total price of all items

#### Scenario: View empty cart
- **WHEN** user navigates to /cart with no items
- **THEN** system displays "Your cart is empty"
- **AND** shows link to browse menu

### Requirement: Modify Cart Quantity
The system SHALL allow users to change product quantities.

#### Scenario: Increase quantity
- **WHEN** user clicks "+" button on cart item
- **THEN** item quantity increases by 1
- **AND** subtotal updates accordingly

#### Scenario: Decrease quantity
- **WHEN** user clicks "-" button on cart item
- **THEN** item quantity decreases by 1
- **AND** if quantity reaches 0, item is removed
- **AND** subtotal updates accordingly

#### Scenario: Set specific quantity
- **WHEN** user enters quantity directly
- **THEN** system validates quantity (1-99)
- **AND** updates item accordingly

### Requirement: Remove from Cart
The system SHALL allow users to remove items from cart.

#### Scenario: Remove single item
- **WHEN** user clicks delete icon on cart item
- **THEN** item is removed from cart
- **AND** total price updates

#### Scenario: Clear entire cart
- **WHEN** user clicks "Clear Cart"
- **THEN** all items are removed
- **AND** cart displays as empty

### Requirement: Cart Persistence
The system SHALL persist cart data across sessions.

#### Scenario: Persist cart for logged in user
- **WHEN** logged in user adds items to cart
- **THEN** cart data is saved to server (Redis)
- **AND** cart is restored on next visit

#### Scenario: Guest cart merges on login
- **WHEN** guest with items logs in
- **THEN** guest cart items are merged with user cart
- **AND** quantities are summed for duplicate products

### Requirement: Real-time Price Calculation
The system SHALL calculate total price in real-time.

#### Scenario: Price updates with quantity changes
- **WHEN** user modifies item quantity
- **THEN** subtotal recalculates immediately
- **AND** total price updates on screen

#### Scenario: Price formatting by locale
- **WHEN** locale is German
- **THEN** price displays as "9,99 €"
- **WHEN** locale is English
- **THEN** price displays as "€9.99"
- **WHEN** locale is Chinese
- **THEN** price displays as "€9.99"
