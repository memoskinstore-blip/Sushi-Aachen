# Order Data Model Specification

## Purpose
Define the data structures for orders, order items, invoices, and related entities to support the e-commerce transaction flow with pickup-only model.

## ADDED Requirements

### Requirement: Order Entity
The system SHALL define an Order entity with the following structure:

```go
type Order struct {
    ID              int64           `json:"id" db:"id"`
    OrderNo         string          `json:"order_no" db:"order_no"`
    UserID          string          `json:"user_id" db:"user_id"`
    Status          string          `json:"status" db:"status"`
    PaymentMethod   string          `json:"payment_method" db:"payment_method"` // "stripe", "paypal", "cash"
    TotalAmount     float64         `json:"total_amount" db:"total_amount"`
    OriginalAmount  float64         `json:"original_amount" db:"original_amount"`
    DiscountAmount  float64         `json:"discount_amount" db:"discount_amount"`
    
    // Payment IDs
    PaymentIntentID *string         `json:"payment_intent_id,omitempty" db:"payment_intent_id"`
    StripeChargeID  *string         `json:"stripe_charge_id,omitempty" db:"stripe_charge_id"`
    PayPalOrderID   *string         `json:"paypal_order_id,omitempty" db:"paypal_order_id"`
    TransactionID   *string         `json:"transaction_id,omitempty" db:"transaction_id"`
    
    // Customer Info (for pickup)
    CustomerInfo    CustomerInfo    `json:"customer_info" db:"-"`
    
    // Pickup Info
    PickupCode      *string         `json:"pickup_code,omitempty" db:"pickup_code"`
    EstimatedReady  *time.Time      `json:"estimated_ready,omitempty" db:"estimated_ready"`
    PickedUpAt      *time.Time      `json:"picked_up_at,omitempty" db:"picked_up_at"`
    
    // Payment Expiration (for online payment)
    PaymentExpiresAt *time.Time     `json:"payment_expires_at,omitempty" db:"payment_expires_at"`
    
    Note            *string         `json:"note,omitempty" db:"note"`
    
    // Timestamps
    CreatedAt       time.Time       `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time       `json:"updated_at" db:"updated_at"`
    PaidAt          *time.Time      `json:"paid_at,omitempty" db:"paid_at"`
    CompletedAt     *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type CustomerInfo struct {
    Name    string `json:"name"`
    Phone   string `json:"phone"`
    Email   string `json:"email"`
}
```

### Requirement: Order Item Entity
The system SHALL define an OrderItem entity with the following structure:

```go
type OrderItem struct {
    ID           int64             `json:"id" db:"id"`
    OrderID      int64             `json:"order_id" db:"order_id"`
    ProductID    int               `json:"product_id" db:"product_id"`
    ProductName  map[string]string `json:"product_name" db:"-"`
    ProductDesc  map[string]string `json:"product_description,omitempty" db:"-"`
    ImageURL     string            `json:"image_url,omitempty" db:"-"`
    Quantity     int               `json:"quantity" db:"quantity"`
    UnitPrice    float64           `json:"unit_price" db:"unit_price"`
    TotalPrice   float64           `json:"total_price" db:"total_price"`
    CreatedAt    time.Time         `json:"created_at" db:"created_at"`
}
```

### Requirement: Invoice Entity
The system SHALL define an Invoice entity for electronic invoice generation:

```go
type Invoice struct {
    ID            int64     `json:"id" db:"id"`
    InvoiceNo     string    `json:"invoice_no" db:"invoice_no"` // e.g., "INV-2025-00001"
    OrderID       int64     `json:"order_id" db:"order_id"`
    OrderNo       string    `json:"order_no" db:"order_no"`
    UserID        string    `json:"user_id" db:"user_id"`
    
    // Invoice Details
    CustomerName  string    `json:"customer_name" db:"customer_name"`
    CustomerEmail string    `json:"customer_email" db:"customer_email"`
    CustomerPhone string    `json:"customer_phone" db:"customer_phone"`
    
    // Items
    Items         []InvoiceItem `json:"items" db:"-"`
    
    // Totals
    Subtotal      float64   `json:"subtotal" db:"subtotal"`
    TaxRate       float64   `json:"tax_rate" db:"tax_rate"` // e.g., 19.0 for German VAT
    TaxAmount     float64   `json:"tax_amount" db:"tax_amount"`
    TotalAmount   float64   `json:"total_amount" db:"total_amount"`
    
    // Payment Info
    PaymentMethod string    `json:"payment_method" db:"payment_method"`
    PaidAt        time.Time `json:"paid_at" db:"paid_at"`
    
    // PDF Storage
    PDFURL        *string   `json:"pdf_url,omitempty" db:"pdf_url"`
    PDFPath       *string   `json:"pdf_path,omitempty" db:"pdf_path"`
    
    CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type InvoiceItem struct {
    Description   string  `json:"description"` // Multi-language product name
    Quantity      int     `json:"quantity"`
    UnitPrice     float64 `json:"unit_price"`
    TotalPrice    float64 `json:"total_price"`
    TaxRate       float64 `json:"tax_rate"` // Per-item tax rate
}
```

### Requirement: Payment Method Enumeration
The system SHALL define payment methods as an enumeration:

```go
const (
    PaymentMethodStripe = "stripe"
    PaymentMethodPayPal = "paypal"
    PaymentMethodCash   = "cash"
)
```

### Requirement: Order Status Enumeration
The system SHALL define order status as an enumeration:

```go
const (
    OrderStatusPending          = "PENDING"           // 待支付
    OrderStatusProcessing       = "PROCESSING"        // 处理中 (Cash or Payment Received)
    OrderStatusPaid             = "PAID"              // 已支付
    OrderStatusCompleted        = "COMPLETED"         // 已完成 (Picked up)
    OrderStatusCancelled        = "CANCELLED"         // 已取消 (Manual)
    OrderStatusCancelledTimeout = "CANCELLED_TIMEOUT" // 超时取消
    OrderStatusRefunded         = "REFUNDED"          // 已退款
)
```

### Requirement: Order Status Descriptions
The system SHALL provide human-readable status descriptions:

| Status | en | de | zh |
|--------|----|----|----|
| PENDING | Pending Payment | Ausstehend | 待支付 |
| PROCESSING | Processing | Wird bearbeitet | 处理中 |
| PAID | Paid | Bezahlt | 已支付 |
| COMPLETED | Completed | Abgeschlossen | 已完成 |
| CANCELLED | Cancelled | Storniert | 已取消 |
| CANCELLED_TIMEOUT | Cancelled (Timeout) | Storniert (Timeout) | 超时取消 |
| REFUNDED | Refunded | Zurückerstattet | 已退款 |

### Requirement: Database Schema
The system SHALL use the following MySQL schema:

```sql
-- Orders table
CREATE TABLE orders (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_no VARCHAR(32) UNIQUE NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    payment_method VARCHAR(16) NOT NULL,
    total_amount DECIMAL(10,2) NOT NULL,
    original_amount DECIMAL(10,2) NOT NULL,
    discount_amount DECIMAL(10,2) DEFAULT 0,
    
    -- Payment IDs
    payment_intent_id VARCHAR(128),
    stripe_charge_id VARCHAR(128),
    paypal_order_id VARCHAR(128),
    transaction_id VARCHAR(128),
    
    -- Customer Info (JSON)
    customer_info JSON NOT NULL,
    
    -- Pickup Info
    pickup_code VARCHAR(16),
    estimated_ready TIMESTAMP NULL,
    picked_up_at TIMESTAMP NULL,
    
    -- Payment Expiration
    payment_expires_at TIMESTAMP NULL,
    
    note TEXT,
    
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    paid_at TIMESTAMP NULL,
    completed_at TIMESTAMP NULL,
    
    -- Indexes
    INDEX idx_user_id (user_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_order_no (order_no),
    INDEX idx_payment_expires (payment_expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Order Items table
CREATE TABLE order_items (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_id BIGINT NOT NULL,
    product_id INT NOT NULL,
    product_name JSON NOT NULL,
    product_description JSON,
    image_url VARCHAR(512),
    quantity INT NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL,
    total_price DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_order_id (order_id),
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Invoices table
CREATE TABLE invoices (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    invoice_no VARCHAR(32) UNIQUE NOT NULL,
    order_id BIGINT NOT NULL,
    order_no VARCHAR(32) NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    
    customer_name VARCHAR(128) NOT NULL,
    customer_email VARCHAR(128),
    customer_phone VARCHAR(32),
    
    subtotal DECIMAL(10,2) NOT NULL,
    tax_rate DECIMAL(5,2) NOT NULL DEFAULT 19.00,
    tax_amount DECIMAL(10,2) NOT NULL,
    total_amount DECIMAL(10,2) NOT NULL,
    
    payment_method VARCHAR(16) NOT NULL,
    paid_at TIMESTAMP NOT NULL,
    
    pdf_url VARCHAR(512),
    pdf_path VARCHAR(512),
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_order_id (order_id),
    INDEX idx_user_id (user_id),
    INDEX idx_invoice_no (invoice_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### Requirement: Invoice Number Generation
The system SHALL generate unique invoice numbers using the following format:

```
Format: INV-YYYY-NNNNNN
Example: INV-2025-000001

Where:
- YYYY: Year
- NNNNNN: Sequential number (6 digits, zero-padded, resets yearly)
```

### Requirement: Order Number Generation
The system SHALL generate unique order numbers using the following format:

```
Format: YYYYMMDDXXXXXXX
Example: 2025122700001

Where:
- YYYYMMDD: Current date
- XXXXXXX: Sequential number (7 digits, zero-padded)
```

### Requirement: Pickup Code Generation
The system SHALL generate unique pickup codes using the following format:

```
Format: XXXXXX
Example: A3K9P2

Format: 6 alphanumeric characters, uppercase
```

### Requirement: Price Precision
The system SHALL handle prices with the following precision:

- **DECIMAL SCALE**: 2 decimal places
- **CURRENCY**: EUR
- **ROUNDING**: Banker's rounding (half to even)

### Requirement: German VAT Handling
The system SHALL support German VAT (Mehrwertsteuer) rates:

| Product Type | VAT Rate | Description |
|--------------|----------|-------------|
| Food | 7% | Food items (sushi, drinks) |
| Beverages | 19% | Soft drinks, alcohol |
| Standard | 19% | Default rate for other items |

### Requirement: JSON Serialization
The system SHALL serialize JSON fields as follows:

- **CustomerInfo**: Stored as JSON in the `customer_info` column
- **ProductName**: Stored as JSON string in the `product_name` column
- **ProductDescription**: Stored as JSON string in the `product_description` column

### Requirement: Timestamp Format
All timestamps SHALL be returned in ISO 8601 format:

```
Example: "2025-12-27T10:30:00+01:00"
```

### Requirement: Timezone
The system SHALL use Central European Time (CET/CEST) for all timestamps:

- **STANDARD TIME**: UTC+1 (CET)
- **DAYLIGHT SAVING**: UTC+2 (CEST)
- **LIBRARY**: Use Go's `time.Location` for Berlin timezone

## MODIFIED Requirements

### Requirement: Cart Item Updates
The existing CartItem model SHALL be extended for order creation:

```go
// MODIFIED: Add UserID to associate cart with user
type Cart struct {
    UserID string    `json:"user_id"`
    Items  []CartItem `json:"items"`
}

// MODIFIED: Add ImageUrl for order snapshots
type CartItem struct {
    ProductID int     `json:"product_id"`
    Quantity  int     `json:"quantity"`
    Price     float64 `json:"price"`
    Name      string  `json:"name"`
    ImageUrl  string  `json:"image_url"` // ADDED
}
```

### Requirement: User Model Extension
The existing User model SHALL be extended with customer info defaults:

```go
// ADDED: Customer info for pickup orders
type CustomerInfo struct {
    Name    string `json:"name"`
    Phone   string `json:"phone"`
    Email   string `json:"email"`
}

// MODIFIED: User model
type User struct {
    ID             string        `json:"id"`
    Email          string        `json:"email"`
    Name           string        `json:"name"`
    Password       string        `json:"-"`
    CreatedAt      time.Time     `json:"created_at"`
    // ADDED: Customer info
    CustomerInfo   CustomerInfo  `json:"customer_info,omitempty"`
}
```

### Requirement: Product Model Extension
The product model SHALL include VAT rate information:

```go
// ADDED: VAT rate for German tax compliance
type Product struct {
    ID             int                  `json:"id"`
    Name           map[string]string    `json:"name"`
    Description    map[string]string    `json:"description"`
    OriginalPrice  float64              `json:"original_price"`
    SeckillPrice   *float64             `json:"seckill_price,omitempty"`
    StockStatus    string               `json:"stock_status"`
    ActivityType   string               `json:"activity_type"`
    ActivityEndTime *time.Time          `json:"activity_end_time,omitempty"`
    Stock          int                  `json:"stock"`
    Images         []string             `json:"images"`
    // ADDED: VAT rate for German tax compliance
    VatRate        float64              `json:"vat_rate"` // 7.0 or 19.0
}
```