-- PostgreSQL 18 Playground Initialization Script
-- This script demonstrates and sets up PostgreSQL 18 features

\echo 'Initializing PostgreSQL 18 Playground...'

-- Create extensions for PostgreSQL 18 features
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS uuid-ossp;

-- PostgreSQL 18: Enable new UUID v7 support (temporal sorting)
\echo 'Testing new UUID v7 generation...'
SELECT 'UUID v7 example: ' || uuidv7() AS uuid_v7_demo;

-- PostgreSQL 18: Create sample tables showcasing new features

-- 1. Virtual Generated Columns (default in PG18)
\echo 'Creating table with virtual generated columns...'
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    tax_rate DECIMAL(5,4) DEFAULT 0.0825,
    -- Virtual generated column (computed on read) - PG18 default
    price_with_tax DECIMAL(10,2) GENERATED ALWAYS AS (price * (1 + tax_rate)) VIRTUAL,
    -- Stored generated column (for comparison)
    price_with_tax_stored DECIMAL(10,2) GENERATED ALWAYS AS (price * (1 + tax_rate)) STORED,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 2. WITHOUT OVERLAPS constraint example (PG18 feature)
\echo 'Creating table with WITHOUT OVERLAPS constraint...'
CREATE TABLE room_bookings (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL,
    booking_period TSTZRANGE NOT NULL,
    guest_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    -- PostgreSQL 18: WITHOUT OVERLAPS constraint
    CONSTRAINT no_overlapping_bookings UNIQUE (room_id, booking_period WITHOUT OVERLAPS)
);

-- 3. NOT ENFORCED constraints (PG18 feature)
\echo 'Creating table with NOT ENFORCED constraint...'
CREATE TABLE user_profiles (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(255) NOT NULL,
    age INTEGER,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    -- Regular constraint
    CONSTRAINT valid_age CHECK (age >= 0 AND age <= 150),
    -- NOT ENFORCED constraint (for migration scenarios)
    CONSTRAINT valid_email_format CHECK (email ~ '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$') NOT ENFORCED
);

-- 4. Enhanced JSON functions (PG18 improvements)
\echo 'Creating table for JSON enhancements testing...'
CREATE TABLE api_logs (
    id SERIAL PRIMARY KEY,
    request_data JSONB NOT NULL,
    response_data JSONB,
    timestamp TIMESTAMPTZ DEFAULT NOW(),
    -- Index on JSON fields for performance testing
    INDEX (timestamp),
    INDEX USING gin(request_data),
    INDEX USING gin(response_data)
);

-- 5. Table for testing new array functions
\echo 'Creating table for array function testing...'
CREATE TABLE data_arrays (
    id SERIAL PRIMARY KEY,
    integers INTEGER[],
    texts TEXT[],
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Insert sample data for testing

-- Products with virtual columns
INSERT INTO products (name, price, tax_rate) VALUES 
('Laptop', 999.99, 0.0825),
('Phone', 599.99, 0.0825),
('Tablet', 399.99, 0.0750),
('Watch', 199.99, 0.0875);

-- Room bookings with overlapping prevention
INSERT INTO room_bookings (room_id, booking_period, guest_name) VALUES 
(101, '[2025-08-01 14:00, 2025-08-01 16:00)', 'John Doe'),
(101, '[2025-08-01 16:30, 2025-08-01 18:00)', 'Jane Smith'),
(102, '[2025-08-01 15:00, 2025-08-01 17:00)', 'Bob Johnson');

-- User profiles with enforced and non-enforced constraints
INSERT INTO user_profiles (username, email, age) VALUES 
('john_doe', 'john@example.com', 30),
('jane_smith', 'jane@example.com', 25),
('bob_johnson', 'bob@example.com', 35);

-- API logs with JSON data
INSERT INTO api_logs (request_data, response_data) VALUES 
('{"endpoint": "/api/users", "method": "GET", "params": {"limit": 10}}', 
 '{"status": 200, "count": 10, "data": [{"id": 1, "name": "John"}]}'),
('{"endpoint": "/api/products", "method": "POST", "body": {"name": "New Product"}}', 
 '{"status": 201, "id": 123, "message": "Created successfully"}');

-- Array test data
INSERT INTO data_arrays (integers, texts) VALUES 
(ARRAY[3, 1, 4, 1, 5, 9, 2, 6], ARRAY['apple', 'banana', 'cherry', 'date']),
(ARRAY[10, 5, 8, 3, 7, 2], ARRAY['zebra', 'alpha', 'beta', 'gamma']);

-- PostgreSQL 18: Test new array functions
\echo 'Testing PostgreSQL 18 array functions...'
SELECT 
    'Original array: ' || integers::text AS original,
    'Sorted array: ' || array_sort(integers)::text AS sorted,
    'Reversed array: ' || array_reverse(integers)::text AS reversed
FROM data_arrays LIMIT 1;

-- Test new string functions
\echo 'Testing new string functions...'
SELECT 
    'Original: "Hello World"' AS original,
    'Casefold: ' || casefold('Hello World') AS casefolded,
    'Reversed: ' || reverse('Hello World'::bytea) AS reversed_bytes;

-- PostgreSQL 18: Test enhanced EXTRACT functionality
\echo 'Testing enhanced EXTRACT functions...'
SELECT 
    'Current timestamp: ' || NOW()::text AS now,
    'Week number: ' || EXTRACT(WEEK FROM NOW()) AS week_number,
    'Quarter: ' || EXTRACT(QUARTER FROM NOW()) AS quarter;

-- Create views to demonstrate monitoring improvements
\echo 'Creating monitoring views for PostgreSQL 18 features...'

-- View for async I/O monitoring
CREATE VIEW pg18_async_io_stats AS
SELECT 
    backend_type,
    object_name,
    context,
    reads,
    read_bytes,
    read_time,
    writes, 
    write_bytes,
    write_time,
    extends,
    extend_bytes,
    extend_time
FROM pg_stat_io
WHERE backend_type IS NOT NULL;

-- View for WAL I/O statistics  
CREATE VIEW pg18_wal_io_stats AS
SELECT
    wal_records,
    wal_fpi,
    wal_bytes,
    wal_buffers_full,
    wal_write,
    wal_sync,
    wal_write_time,
    wal_sync_time,
    stats_reset
FROM pg_stat_wal;

-- View for backend memory contexts
CREATE VIEW pg18_memory_contexts AS
SELECT 
    name,
    type,
    parent,
    level,
    total_bytes,
    total_nblocks,
    free_bytes,
    free_chunks,
    used_bytes
FROM pg_backend_memory_contexts() 
ORDER BY used_bytes DESC;

-- PostgreSQL 18: Create indexes with new features
\echo 'Creating indexes with PostgreSQL 18 enhancements...'

-- B-tree index that can use skip scans
CREATE INDEX idx_products_name_price ON products (name, price);

-- GIN index built in parallel (PG18 feature)
CREATE INDEX CONCURRENTLY idx_api_logs_request_gin ON api_logs USING gin(request_data);

-- Partial index with new optimization
CREATE INDEX idx_recent_bookings ON room_bookings (room_id, booking_period) 
WHERE created_at > NOW() - INTERVAL '30 days';

-- PostgreSQL 18: Test improved pg_stat_statements
\echo 'Testing enhanced pg_stat_statements...'
SELECT 
    query,
    calls,
    total_exec_time,
    mean_exec_time,
    parallel_workers_to_launch,
    parallel_workers_launched
FROM pg_stat_statements 
ORDER BY total_exec_time DESC 
LIMIT 5;

-- Create sample stored procedures showcasing PG18 features
\echo 'Creating stored procedures with PostgreSQL 18 features...'

-- Function using new cursor syntax with =>
CREATE OR REPLACE FUNCTION get_product_cursor(p_min_price DECIMAL => 0)
RETURNS REFCURSOR AS $$
DECLARE
    cur REFCURSOR;
BEGIN
    OPEN cur FOR 
        SELECT id, name, price, price_with_tax 
        FROM products 
        WHERE price >= p_min_price
        ORDER BY price;
    RETURN cur;
END;
$$ LANGUAGE plpgsql;

-- Function demonstrating virtual column performance
CREATE OR REPLACE FUNCTION compare_virtual_stored_performance()
RETURNS TABLE(
    test_type TEXT,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    start_time TIMESTAMPTZ;
    end_time TIMESTAMPTZ;
BEGIN
    -- Test virtual column performance
    start_time := clock_timestamp();
    PERFORM price_with_tax FROM products;
    end_time := clock_timestamp();
    
    test_type := 'Virtual Generated Column';
    execution_time_ms := EXTRACT(MILLISECONDS FROM (end_time - start_time));
    RETURN NEXT;
    
    -- Test stored column performance  
    start_time := clock_timestamp();
    PERFORM price_with_tax_stored FROM products;
    end_time := clock_timestamp();
    
    test_type := 'Stored Generated Column';
    execution_time_ms := EXTRACT(MILLISECONDS FROM (end_time - start_time));
    RETURN NEXT;
END;
$$ LANGUAGE plpgsql;

-- Grant permissions for playground user
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO playground;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO playground;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO playground;

-- Final success message
\echo 'PostgreSQL 18 Playground initialization completed successfully!'
\echo 'Key features initialized:'
\echo '  ✓ Virtual Generated Columns (default behavior)'
\echo '  ✓ WITHOUT OVERLAPS constraints'
\echo '  ✓ NOT ENFORCED constraints'
\echo '  ✓ Enhanced JSON functions'
\echo '  ✓ New array functions (array_sort, array_reverse)'
\echo '  ✓ New string functions (casefold, reverse for bytea)'
\echo '  ✓ Enhanced EXTRACT with WEEK support'
\echo '  ✓ UUID v7 generation'
\echo '  ✓ Monitoring views for async I/O and WAL stats'
\echo '  ✓ Sample data for testing and benchmarking'
\echo ''
\echo 'Ready for PostgreSQL 18 feature exploration!'