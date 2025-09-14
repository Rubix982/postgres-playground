-- PostgreSQL 18 Feature Demonstration Schema
-- This schema showcases all major PostgreSQL 18 features with realistic examples

\echo 'Creating PostgreSQL 18 feature demonstration schema...'

-- =============================================================================
-- VIRTUAL GENERATED COLUMNS (Default in PG18)
-- =============================================================================

-- E-commerce product catalog with virtual generated columns
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    brand VARCHAR(100),
    category VARCHAR(100),
    base_price DECIMAL(10,2) NOT NULL,
    tax_rate DECIMAL(5,4) DEFAULT 0.0825,
    discount_percent DECIMAL(5,2) DEFAULT 0.00,
    weight_kg DECIMAL(8,3),
    length_cm INTEGER,
    width_cm INTEGER, 
    height_cm INTEGER,
    stock_quantity INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Virtual generated columns (PG18 default - no VIRTUAL keyword needed)
    final_price GENERATED ALWAYS AS (
        base_price * (1 - discount_percent/100) * (1 + tax_rate)
    ),
    
    discount_amount GENERATED ALWAYS AS (
        base_price * discount_percent / 100
    ),
    
    tax_amount GENERATED ALWAYS AS (
        base_price * (1 - discount_percent/100) * tax_rate
    ),
    
    volume_cubic_cm GENERATED ALWAYS AS (
        length_cm * width_cm * height_cm
    ),
    
    -- Stored generated column for comparison (explicit STORED keyword)
    final_price_stored GENERATED ALWAYS AS (
        base_price * (1 - discount_percent/100) * (1 + tax_rate)
    ) STORED,
    
    -- Category-based pricing tier
    pricing_tier GENERATED ALWAYS AS (
        CASE 
            WHEN base_price < 50 THEN 'Budget'
            WHEN base_price < 200 THEN 'Standard'
            WHEN base_price < 1000 THEN 'Premium'
            ELSE 'Luxury'
        END
    )
);

-- =============================================================================
-- WITHOUT OVERLAPS CONSTRAINTS (New in PG18)
-- =============================================================================

-- Room booking system with temporal constraints
CREATE TABLE room_bookings (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL,
    booking_period TSTZRANGE NOT NULL,
    guest_name VARCHAR(255) NOT NULL,
    purpose VARCHAR(100),
    capacity INTEGER,
    equipment_needed TEXT[],
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- WITHOUT OVERLAPS constraint prevents overlapping bookings
    CONSTRAINT no_overlapping_bookings UNIQUE (room_id, booking_period WITHOUT OVERLAPS)
);

-- Employee shift scheduling with overlap prevention
CREATE TABLE employee_shifts (
    id SERIAL PRIMARY KEY,
    employee_id INTEGER NOT NULL,
    shift_period TSTZRANGE NOT NULL,
    department VARCHAR(50),
    role VARCHAR(50),
    hourly_rate DECIMAL(8,2),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Prevent overlapping shifts for same employee
    CONSTRAINT no_overlapping_shifts UNIQUE (employee_id, shift_period WITHOUT OVERLAPS),
    
    -- Virtual columns for shift analysis
    shift_duration_hours GENERATED ALWAYS AS (
        EXTRACT(EPOCH FROM (upper(shift_period) - lower(shift_period))) / 3600
    ),
    
    shift_pay GENERATED ALWAYS AS (
        hourly_rate * EXTRACT(EPOCH FROM (upper(shift_period) - lower(shift_period))) / 3600
    ),
    
    shift_day GENERATED ALWAYS AS (
        date_trunc('day', lower(shift_period))::date
    )
);

-- =============================================================================
-- NOT ENFORCED CONSTRAINTS (New in PG18)
-- =============================================================================

-- User profiles with flexible validation
CREATE TABLE user_profiles (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    birth_date DATE,
    height_cm INTEGER,
    weight_kg DECIMAL(5,2),
    phone VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Regular enforced constraints
    CONSTRAINT valid_age CHECK (
        birth_date IS NULL OR 
        birth_date <= CURRENT_DATE - INTERVAL '13 years'
    ),
    
    CONSTRAINT valid_measurements CHECK (
        (height_cm IS NULL OR height_cm BETWEEN 50 AND 300) AND
        (weight_kg IS NULL OR weight_kg BETWEEN 20 AND 500)
    ),
    
    -- NOT ENFORCED constraints for migration scenarios
    CONSTRAINT valid_email_format CHECK (
        email ~ '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'
    ) NOT ENFORCED,
    
    CONSTRAINT valid_phone_format CHECK (
        phone IS NULL OR 
        phone ~ '^[\+]?[1-9][\d]{0,15}$'
    ) NOT ENFORCED,
    
    -- Virtual generated columns for user analysis
    age GENERATED ALWAYS AS (
        CASE 
            WHEN birth_date IS NOT NULL 
            THEN EXTRACT(YEAR FROM AGE(CURRENT_DATE, birth_date))
            ELSE NULL
        END
    ),
    
    bmi GENERATED ALWAYS AS (
        CASE 
            WHEN height_cm IS NOT NULL AND weight_kg IS NOT NULL AND height_cm > 0
            THEN ROUND((weight_kg / POWER(height_cm / 100.0, 2))::numeric, 2)
            ELSE NULL
        END
    ),
    
    bmi_category GENERATED ALWAYS AS (
        CASE 
            WHEN height_cm IS NULL OR weight_kg IS NULL OR height_cm = 0 THEN NULL
            WHEN weight_kg / POWER(height_cm / 100.0, 2) < 18.5 THEN 'Underweight'
            WHEN weight_kg / POWER(height_cm / 100.0, 2) < 25 THEN 'Normal'
            WHEN weight_kg / POWER(height_cm / 100.0, 2) < 30 THEN 'Overweight'
            ELSE 'Obese'
        END
    ),
    
    full_name GENERATED ALWAYS AS (
        TRIM(COALESCE(first_name, '') || ' ' || COALESCE(last_name, ''))
    )
);

-- =============================================================================
-- ENHANCED JSON AND ARRAY FUNCTIONS (Improved in PG18)
-- =============================================================================

-- IoT sensor data with JSON and array enhancements
CREATE TABLE sensor_readings (
    id SERIAL PRIMARY KEY,
    sensor_id INTEGER NOT NULL,
    location VARCHAR(100),
    timestamp TIMESTAMPTZ DEFAULT NOW(),
    temperature_c DECIMAL(5,2),
    humidity_percent DECIMAL(5,2),
    pressure_hpa DECIMAL(7,2),
    battery_level INTEGER,
    raw_data JSONB,
    measurements DECIMAL[],
    tags TEXT[],
    
    -- Virtual columns using enhanced JSON functions
    temperature_f GENERATED ALWAYS AS (
        temperature_c * 9/5 + 32
    ),
    
    heat_index GENERATED ALWAYS AS (
        CASE 
            WHEN temperature_c >= 27 AND humidity_percent >= 40
            THEN temperature_c + (humidity_percent - 40) * 0.1
            ELSE temperature_c 
        END
    ),
    
    comfort_level GENERATED ALWAYS AS (
        CASE 
            WHEN temperature_c BETWEEN 20 AND 26 AND humidity_percent BETWEEN 40 AND 60 THEN 'Comfortable'
            WHEN temperature_c < 18 OR temperature_c > 28 THEN 'Uncomfortable'
            WHEN humidity_percent < 30 OR humidity_percent > 70 THEN 'Humid/Dry'
            ELSE 'Acceptable'
        END
    ),
    
    -- New PG18 array functions
    measurement_count GENERATED ALWAYS AS (
        CASE WHEN measurements IS NOT NULL THEN array_length(measurements, 1) ELSE 0 END
    ),
    
    -- Using array_sort and array_reverse (new in PG18)
    measurements_sorted GENERATED ALWAYS AS (
        CASE WHEN measurements IS NOT NULL THEN array_sort(measurements) ELSE NULL END
    ),
    
    reading_hour GENERATED ALWAYS AS (
        date_trunc('hour', timestamp)
    )
);

-- =============================================================================
-- FINANCIAL TRANSACTIONS WITH ADVANCED CALCULATIONS
-- =============================================================================

-- Financial transactions showcasing numeric improvements
CREATE TABLE financial_transactions (
    id SERIAL PRIMARY KEY,
    transaction_type VARCHAR(20) NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    exchange_rate DECIMAL(12,6) DEFAULT 1.000000,
    fee_rate DECIMAL(6,4) DEFAULT 0.0000,
    account_id INTEGER NOT NULL,
    reference VARCHAR(50) UNIQUE,
    timestamp TIMESTAMPTZ DEFAULT NOW(),
    metadata JSONB,
    
    -- Virtual generated columns for financial calculations
    amount_usd GENERATED ALWAYS AS (
        amount * exchange_rate
    ),
    
    fee_amount GENERATED ALWAYS AS (
        amount * fee_rate
    ),
    
    net_amount GENERATED ALWAYS AS (
        CASE 
            WHEN transaction_type IN ('withdrawal', 'payment') 
            THEN amount + (amount * fee_rate)
            ELSE amount - (amount * fee_rate)
        END
    ),
    
    transaction_date GENERATED ALWAYS AS (
        timestamp::date
    ),
    
    transaction_month GENERATED ALWAYS AS (
        date_trunc('month', timestamp)::date
    ),
    
    -- Enhanced risk scoring
    risk_score GENERATED ALWAYS AS (
        CASE 
            WHEN amount > 10000 THEN 3
            WHEN amount > 1000 THEN 2
            WHEN transaction_type = 'withdrawal' AND amount > 500 THEN 2
            ELSE 1
        END
    ),
    
    risk_category GENERATED ALWAYS AS (
        CASE 
            WHEN amount > 10000 OR (transaction_type = 'withdrawal' AND amount > 5000) THEN 'High'
            WHEN amount > 1000 THEN 'Medium'
            ELSE 'Low'
        END
    )
);

-- =============================================================================
-- INDEXES FOR PERFORMANCE TESTING (Enhanced in PG18)
-- =============================================================================

-- B-tree indexes that can use skip scans (new in PG18)
CREATE INDEX idx_products_category_price ON products (category, base_price);
CREATE INDEX idx_products_brand_price ON products (brand, base_price);

-- Indexes on generated columns
CREATE INDEX idx_products_pricing_tier ON products (pricing_tier);
CREATE INDEX idx_products_final_price ON products (final_price);

-- GIN indexes (can now be built in parallel in PG18)
CREATE INDEX CONCURRENTLY idx_sensor_raw_data_gin ON sensor_readings USING gin(raw_data);
CREATE INDEX CONCURRENTLY idx_sensor_tags_gin ON sensor_readings USING gin(tags);
CREATE INDEX CONCURRENTLY idx_financial_metadata_gin ON financial_transactions USING gin(metadata);

-- Partial indexes for better performance
CREATE INDEX idx_recent_bookings ON room_bookings (room_id, booking_period) 
WHERE created_at > NOW() - INTERVAL '30 days';

CREATE INDEX idx_high_value_transactions ON financial_transactions (account_id, amount, timestamp)
WHERE amount > 1000;

-- =============================================================================
-- SAMPLE DATA INSERTION
-- =============================================================================

\echo 'Inserting sample data...'

-- Sample products
INSERT INTO products (name, brand, category, base_price, tax_rate, discount_percent, weight_kg, length_cm, width_cm, height_cm, stock_quantity) VALUES
('Laptop Pro 15"', 'TechBrand', 'Electronics', 1299.99, 0.0825, 5.00, 2.1, 35, 24, 2, 50),
('Wireless Headphones', 'AudioTech', 'Electronics', 199.99, 0.0825, 10.00, 0.3, 20, 18, 8, 120),
('Running Shoes', 'SportsCorp', 'Sports', 89.99, 0.0825, 15.00, 0.4, 30, 12, 10, 200),
('Coffee Maker', 'KitchenPlus', 'Home', 149.99, 0.0825, 0.00, 3.2, 25, 20, 35, 75),
('Smartphone', 'MobileTech', 'Electronics', 699.99, 0.0825, 8.00, 0.2, 15, 7, 1, 300);

-- Sample room bookings
INSERT INTO room_bookings (room_id, booking_period, guest_name, purpose, capacity) VALUES
(101, '[2025-08-03 09:00, 2025-08-03 11:00)', 'John Smith', 'Team Meeting', 8),
(101, '[2025-08-03 14:00, 2025-08-03 16:00)', 'Jane Doe', 'Client Presentation', 12),
(102, '[2025-08-03 10:00, 2025-08-03 12:00)', 'Bob Johnson', 'Training Session', 15),
(103, '[2025-08-03 13:00, 2025-08-03 17:00)', 'Alice Brown', 'Workshop', 20);

-- Sample user profiles
INSERT INTO user_profiles (username, email, first_name, last_name, birth_date, height_cm, weight_kg, phone) VALUES
('jsmith', 'john.smith@example.com', 'John', 'Smith', '1985-03-15', 175, 70.5, '+1234567890'),
('jdoe', 'jane.doe@example.com', 'Jane', 'Doe', '1990-07-22', 165, 58.2, '+1234567891'),
('bjohnson', 'bob.johnson@example.com', 'Bob', 'Johnson', '1982-11-08', 180, 85.0, '+1234567892'),
('abrown', 'alice.brown@example.com', 'Alice', 'Brown', '1995-01-30', 170, 62.8, '+1234567893');

-- Sample sensor readings
INSERT INTO sensor_readings (sensor_id, location, temperature_c, humidity_percent, pressure_hpa, battery_level, raw_data, measurements, tags) VALUES
(1, 'Building A - Floor 1', 22.5, 45.2, 1013.25, 85, '{"calibration": "2025-07-01", "firmware": "1.2.3"}', ARRAY[22.5, 45.2, 1013.25], ARRAY['indoor', 'hvac', 'comfort']),
(2, 'Building A - Floor 2', 21.8, 48.1, 1012.80, 92, '{"calibration": "2025-07-01", "firmware": "1.2.3"}', ARRAY[21.8, 48.1, 1012.80], ARRAY['indoor', 'hvac', 'office']),
(3, 'Building B - Warehouse', 18.5, 65.3, 1014.10, 78, '{"calibration": "2025-06-15", "firmware": "1.1.9"}', ARRAY[18.5, 65.3, 1014.10], ARRAY['warehouse', 'storage', 'cool']),
(4, 'Outdoor Station', 28.2, 72.5, 1011.95, 65, '{"calibration": "2025-07-15", "firmware": "1.3.1"}', ARRAY[28.2, 72.5, 1011.95], ARRAY['outdoor', 'weather', 'hot']);

-- Sample financial transactions
INSERT INTO financial_transactions (transaction_type, amount, currency, exchange_rate, fee_rate, account_id, reference, metadata) VALUES
('deposit', 1500.00, 'USD', 1.000000, 0.0000, 1001, 'DEP001', '{"source": "bank_transfer", "reference": "EXT123"}'),
('payment', 89.99, 'USD', 1.000000, 0.0250, 1001, 'PAY001', '{"merchant": "SportsCorp", "category": "sports"}'),
('withdrawal', 200.00, 'USD', 1.000000, 0.0350, 1001, 'WTH001', '{"atm_location": "Main St Branch", "card_type": "debit"}'),
('transfer', 500.00, 'EUR', 0.850000, 0.0150, 1002, 'TRF001', '{"destination_country": "DE", "purpose": "personal"}'),
('refund', 199.99, 'USD', 1.000000, 0.0000, 1001, 'REF001', '{"original_transaction": "PAY001", "reason": "defective_product"}'');

\echo 'Sample data inserted successfully!'

-- =============================================================================
-- TESTING QUERIES FOR POSTGRESQL 18 FEATURES
-- =============================================================================

\echo 'Creating test queries for PostgreSQL 18 features...'
\echo ''
\echo '-- Test virtual generated columns performance:'
\echo 'SELECT name, base_price, final_price, final_price_stored, pricing_tier FROM products LIMIT 5;'
\echo ''
\echo '-- Test WITHOUT OVERLAPS constraint (this should fail):'
\echo 'INSERT INTO room_bookings (room_id, booking_period, guest_name) VALUES (101, ''[2025-08-03 10:00, 2025-08-03 12:00)'', ''Test User'');'
\echo ''
\echo '-- Test NOT ENFORCED constraint (this should succeed with invalid email):'
\echo 'INSERT INTO user_profiles (username, email, first_name) VALUES (''testuser'', ''invalid-email'', ''Test'');'
\echo ''
\echo '-- Test new array functions:'
\echo 'SELECT measurements, measurements_sorted FROM sensor_readings WHERE measurements IS NOT NULL LIMIT 3;'
\echo ''
\echo '-- Test enhanced JSON operations:'
\echo 'SELECT raw_data, raw_data->>''firmware'' as firmware_version FROM sensor_readings WHERE raw_data IS NOT NULL;'
\echo ''
\echo '-- Test skip scan capability (should use index efficiently):'
\echo 'EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM products WHERE base_price > 500 ORDER BY base_price LIMIT 10;'
\echo ''

\echo 'PostgreSQL 18 feature demonstration schema created successfully!'
\echo 'Tables created with PostgreSQL 18 features:'
\echo '  ✓ products - Virtual generated columns (default behavior)'
\echo '  ✓ room_bookings - WITHOUT OVERLAPS constraints'
\echo '  ✓ employee_shifts - Temporal constraints'
\echo '  ✓ user_profiles - NOT ENFORCED constraints'
\echo '  ✓ sensor_readings - Enhanced JSON/array functions'
\echo '  ✓ financial_transactions - Advanced numeric calculations'
\echo '  ✓ Indexes optimized for skip scans and parallel GIN building'