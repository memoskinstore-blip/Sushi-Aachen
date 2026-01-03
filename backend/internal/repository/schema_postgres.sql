-- PostgreSQL Schema for Sushi Aachen PWA
-- Database: PostgreSQL (Tested with 14+)
-- Run this script to create all tables

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- =====================================================
-- USERS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    preferred_language VARCHAR(10) DEFAULT 'de',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- =====================================================
-- ADMIN TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS admins (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'admin',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_admins_username ON admins(username);

-- =====================================================
-- PRODUCTS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS products (
    id BIGSERIAL PRIMARY KEY,
    name JSONB NOT NULL,
    description JSONB,
    original_price DECIMAL(10, 2) NOT NULL,
    seckill_price DECIMAL(10, 2),
    stock_status VARCHAR(50) DEFAULT 'available',
    stock_quantity INTEGER DEFAULT 0,
    activity_type VARCHAR(50) DEFAULT 'none',
    image_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_products_status ON products(stock_status);
CREATE INDEX IF NOT EXISTS idx_products_activity ON products(activity_type);

-- =====================================================
-- ORDERS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    order_number VARCHAR(50) NOT NULL UNIQUE,
    user_id BIGINT,
    customer_info JSONB NOT NULL,
    items JSONB NOT NULL,
    subtotal DECIMAL(10, 2) NOT NULL,
    discount DECIMAL(10, 2) DEFAULT 0,
    total DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    payment_method VARCHAR(50),
    payment_id VARCHAR(255),
    coupon_code VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    paid_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    cancelled_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_number ON orders(order_number);
CREATE INDEX IF NOT EXISTS idx_orders_created ON orders(created_at);

-- =====================================================
-- ORDER ITEMS TABLE (for detailed order tracking)
-- =====================================================
CREATE TABLE IF NOT EXISTS order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL,
    product_name JSONB NOT NULL,
    quantity INTEGER NOT NULL,
    unit_price DECIMAL(10, 2) NOT NULL,
    subtotal DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);

-- =====================================================
-- COUPONS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS coupons (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(100) NOT NULL UNIQUE,
    discount_type VARCHAR(20) NOT NULL,
    discount_value DECIMAL(10, 2) NOT NULL,
    min_order_amount DECIMAL(10, 2) DEFAULT 0,
    max_discount DECIMAL(10, 2),
    usage_limit INTEGER,
    usage_count INTEGER DEFAULT 0,
    valid_from TIMESTAMP WITH TIME ZONE,
    valid_until TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_coupons_code ON coupons(code);
CREATE INDEX IF NOT EXISTS idx_coupons_active ON coupons(is_active);

-- =====================================================
-- COUPON USAGES TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS coupon_usages (
    id BIGSERIAL PRIMARY KEY,
    coupon_id BIGINT NOT NULL REFERENCES coupons(id),
    user_id BIGINT NOT NULL,
    order_id BIGINT NOT NULL,
    discount_amount DECIMAL(10, 2) NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(coupon_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_coupon_usages_coupon ON coupon_usages(coupon_id);
CREATE INDEX IF NOT EXISTS idx_coupon_usages_user ON coupon_usages(user_id);

-- =====================================================
-- GROUP BUYS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS group_buys (
    id BIGSERIAL PRIMARY KEY,
    share_code VARCHAR(20) NOT NULL UNIQUE,
    product_id BIGINT NOT NULL REFERENCES products(id),
    initiator_user_id BIGINT NOT NULL,
    title JSONB NOT NULL,
    required_participants INTEGER NOT NULL DEFAULT 2,
    current_participants INTEGER DEFAULT 1,
    price DECIMAL(10, 2) NOT NULL,
    original_price DECIMAL(10, 2) NOT NULL,
    discount_percent INTEGER,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    order_id BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP WITH TIME ZONE,
    cancelled_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_group_buys_code ON group_buys(share_code);
CREATE INDEX IF NOT EXISTS idx_group_buys_status ON group_buys(status);
CREATE INDEX IF NOT EXISTS idx_group_buys_product ON group_buys(product_id);
CREATE INDEX IF NOT EXISTS idx_group_buys_user ON group_buys(initiator_user_id);
CREATE INDEX IF NOT EXISTS idx_group_buys_expires ON group_buys(expires_at);

-- =====================================================
-- GROUP BUY PARTICIPANTS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS group_buy_participants (
    id BIGSERIAL PRIMARY KEY,
    group_buy_id BIGINT NOT NULL REFERENCES group_buys(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL,
    user_name VARCHAR(255) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    order_id BIGINT,
    joined_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_buy_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_gb_participants_group ON group_buy_participants(group_buy_id);
CREATE INDEX IF NOT EXISTS idx_gb_participants_user ON group_buy_participants(user_id);

-- =====================================================
-- PUSH SUBSCRIPTIONS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS push_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT,
    endpoint TEXT NOT NULL,
    p256dh VARCHAR(255) NOT NULL,
    auth VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(endpoint)
);

CREATE INDEX IF NOT EXISTS idx_push_subscriptions_user ON push_subscriptions(user_id);

-- =====================================================
-- INVOICES TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS invoices (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL UNIQUE REFERENCES orders(id),
    invoice_number VARCHAR(100) NOT NULL UNIQUE,
    customer_data JSONB NOT NULL,
    items JSONB NOT NULL,
    subtotal DECIMAL(10, 2) NOT NULL,
    tax DECIMAL(10, 2),
    total DECIMAL(10, 2) NOT NULL,
    pdf_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_invoices_order ON invoices(order_id);
CREATE INDEX IF NOT EXISTS idx_invoices_number ON invoices(invoice_number);

-- =====================================================
-- TRIGGER FUNCTIONS
-- =====================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply updated_at trigger to relevant tables
DO $$
DECLARE
    t TEXT;
BEGIN
    FOR t IN 
        SELECT table_name 
        FROM information_schema.columns 
        WHERE column_name = 'updated_at' 
        AND table_schema = 'public'
    LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS update_%I_updated_at ON %I', t, t);
        EXECUTE format('
            CREATE TRIGGER update_%I_updated_at
            BEFORE UPDATE ON %I
            FOR EACH ROW
            EXECUTE FUNCTION update_updated_at_column()', t, t);
    END LOOP;
END;
$$;

-- =====================================================
-- PAYMENT METHODS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS payment_methods (
    id BIGSERIAL PRIMARY KEY,
    payment_type VARCHAR(50) NOT NULL UNIQUE,
    name JSONB NOT NULL,
    description JSONB,
    icon VARCHAR(255),
    display_order INTEGER DEFAULT 0,
    is_enabled BOOLEAN DEFAULT true,
    config JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_payment_methods_enabled ON payment_methods(is_enabled);
CREATE INDEX IF NOT EXISTS idx_payment_methods_order ON payment_methods(display_order);

-- =====================================================
-- SEED DATA
-- =====================================================

-- Insert default admin (password: admin123 - should be changed in production)
INSERT INTO admins (username, password_hash, role)
VALUES ('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZRGdjGj/n3.a.tq8HzPwZSTQI/6a.', 'admin')
ON CONFLICT (username) DO NOTHING;

-- Insert sample products
INSERT INTO products (name, description, original_price, seckill_price, stock_status, activity_type, image_url)
VALUES 
(
    '{"zh": "三文鱼刺身", "de": "Lachs Sashimi", "en": "Salmon Sashimi"}',
    '{"zh": "新鲜三文鱼，入口即化", "de": "Frischer Lachs, schmilzt auf der Zunge", "en": "Fresh salmon, melts in your mouth"}',
    12.99, 9.99, 'available', 'seckill', 'https://images.unsplash.com/photo-1579584425555-c3ce17fd4351?w=400'
),
(
    '{"zh": "天妇罗拼盘", "de": "Tempura Platte", "en": "Tempura Platter"}',
    '{"zh": "酥脆天妇罗，虾蔬菜组合", "de": "Knusprige Tempura mit Garnelen und Gemüse", "en": "Crispy tempura with shrimp and vegetables"}',
    16.99, 12.99, 'available', 'seckill', 'https://images.unsplash.com/photo-1563245372-f21724e3856d?w=400'
),
(
    '{"zh": "加州卷", "de": "California Roll", "en": "California Roll"}',
    '{"zh": "蟹肉黄瓜卷", "de": "Krabbenfleisch mit Gurke", "en": "Crab meat with cucumber"}',
    11.99, 8.99, 'available', 'seckill', 'https://images.unsplash.com/photo-1579584425555-c3ce17fd4351?w=400'
),
(
    '{"zh": "味增汤", "de": "Miso Suppe", "en": "Miso Soup"}',
    '{"zh": "传统日式味增汤", "de": "Traditionelle japanische Miso-Suppe", "en": "Traditional Japanese miso soup"}',
    4.99, NULL, 'available', 'none', 'https://images.unsplash.com/photo-1547592166-23acbe3a624b?w=400'
),
(
    '{"zh": "鳗鱼寿司卷", "de": "Ebi Udon", "en": "Ebi Udon"}',
    '{"zh": "鲜虾乌冬面", "de": "Frische Garnelen Udon", "en": "Fresh shrimp udon"}',
    14.99, NULL, 'available', 'none', 'https://images.unsplash.com/photo-1579871494447-9811cf80d66c?w=400'
),
(
    '{"zh": "拉面", "de": "Ramen", "en": "Ramen"}',
    '{"zh": "日式豚骨拉面", "de": "Japanische Tonkotsu Ramen", "en": "Japanese tonkotsu ramen"}',
    13.99, NULL, 'sold_out', 'none', 'https://images.unsplash.com/photo-1569718212165-3a8278d5f624?w=400'
)
ON CONFLICT DO NOTHING;

-- Insert sample coupons
INSERT INTO coupons (code, discount_type, discount_value, min_order_amount, usage_limit, valid_until)
VALUES 
('WELCOME10', 'percent', 10.00, 20.00, 100, CURRENT_TIMESTAMP + INTERVAL '30 days'),
('FIRST5', 'fixed', 5.00, 15.00, 50, CURRENT_TIMESTAMP + INTERVAL '14 days')
ON CONFLICT (code) DO NOTHING;

-- Insert default payment methods
INSERT INTO payment_methods (payment_type, name, description, icon, display_order, is_enabled, config)
VALUES 
(
    'paypal',
    '{"zh": "PayPal", "de": "PayPal", "en": "PayPal"}',
    '{"zh": "通过PayPal在线支付", "de": "Online-Zahlung per PayPal", "en": "PayPal online payment"}',
    'paypal',
    1,
    true,
    '{}'
),
(
    'cash',
    '{"zh": "现金支付", "de": "Barzahlung", "en": "Cash Payment"}',
    '{"zh": "到店取货时现金支付", "de": "Bezahlung bei Abholung", "en": "Pay cash when picking up"}',
    'cash',
    2,
    true,
    '{}'
),
(
    'wechat',
    '{"zh": "微信支付", "de": "WeChat Pay", "en": "WeChat Pay"}',
    '{"zh": "微信扫码支付", "de": "WeChat QR-Code Zahlung", "en": "WeChat QR code payment"}',
    'wechat',
    3,
    false,
    '{}'
),
(
    'alipay',
    '{"zh": "支付宝", "de": "Alipay", "en": "Alipay"}',
    '{"zh": "支付宝扫码支付", "de": "Alipay QR-Code Zahlung", "en": "Alipay QR code payment"}',
    'alipay',
    4,
    false,
    '{}'
),
(
    'stripe',
    '{"zh": "信用卡/借记卡", "de": "Kredit-/Debitkarte", "en": "Credit/Debit Card"}',
    '{"zh": "通过Stripe支付", "de": "Zahlung per Stripe", "en": "Stripe card payment"}',
    'credit-card',
    5,
    false,
    '{}'
)
ON CONFLICT (payment_type) DO NOTHING;

-- =====================================================
-- COMMENTS
-- =====================================================
-- To view this schema in pgAdmin or psql:
-- \i schema_postgres.sql
--
-- To drop all tables (WARNING: destroys all data):
-- DROP SCHEMA public CASCADE;
-- CREATE SCHEMA public;
