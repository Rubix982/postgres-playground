-- PostgreSQL 18 Enhanced Monitoring Views
-- Create helpful views for monitoring new PostgreSQL 18 features

\echo 'Creating PostgreSQL 18 monitoring views...'

-- View for enhanced pg_stat_io analysis
CREATE VIEW pg18_io_performance AS
SELECT 
    backend_type,
    object_name,
    context,
    reads,
    read_bytes,
    CASE WHEN reads > 0 THEN read_bytes::float / reads ELSE 0 END as avg_read_bytes,
    read_time,
    CASE WHEN reads > 0 THEN read_time / reads ELSE 0 END as avg_read_time_ms,
    writes,
    write_bytes,
    CASE WHEN writes > 0 THEN write_bytes::float / writes ELSE 0 END as avg_write_bytes,
    write_time,
    CASE WHEN writes > 0 THEN write_time / writes ELSE 0 END as avg_write_time_ms,
    extends,
    extend_bytes,
    extend_time,
    -- Calculate I/O efficiency metrics
    CASE 
        WHEN (reads + writes + extends) > 0 
        THEN (read_bytes + write_bytes + extend_bytes)::float / (reads + writes + extends)
        ELSE 0 
    END as avg_io_size_bytes,
    -- I/O throughput in MB/s (approximate)
    CASE 
        WHEN (read_time + write_time + extend_time) > 0 
        THEN (read_bytes + write_bytes + extend_bytes)::float / 1024 / 1024 / ((read_time + write_time + extend_time) / 1000)
        ELSE 0 
    END as throughput_mb_per_sec
FROM pg_stat_io 
WHERE backend_type IS NOT NULL
ORDER BY (reads + writes + extends) DESC;

-- View for WAL I/O analysis (enhanced in PG18)
CREATE VIEW pg18_wal_performance AS
SELECT 
    wal_records,
    wal_fpi,
    wal_bytes,
    wal_buffers_full,
    wal_write,
    wal_sync,
    wal_write_time,
    wal_sync_time,
    -- Calculate WAL efficiency metrics
    CASE WHEN wal_records > 0 THEN wal_bytes::float / wal_records ELSE 0 END as avg_record_size_bytes,
    CASE WHEN wal_write > 0 THEN wal_write_time / wal_write ELSE 0 END as avg_write_time_ms,
    CASE WHEN wal_sync > 0 THEN wal_sync_time / wal_sync ELSE 0 END as avg_sync_time_ms,
    -- WAL write throughput
    CASE 
        WHEN wal_write_time > 0 
        THEN wal_bytes::float / 1024 / 1024 / (wal_write_time / 1000)
        ELSE 0 
    END as write_throughput_mb_per_sec,
    -- Buffer utilization
    CASE WHEN (wal_write + wal_buffers_full) > 0 THEN wal_buffers_full::float / (wal_write + wal_buffers_full) * 100 ELSE 0 END as buffer_full_ratio_percent
FROM pg_stat_wal;

-- View for generated columns analysis (virtual vs stored)
CREATE VIEW pg18_generated_columns AS
SELECT 
    n.nspname as schema_name,
    c.relname as table_name,
    a.attname as column_name,
    CASE 
        WHEN a.attgenerated = 'v' THEN 'virtual'
        WHEN a.attgenerated = 's' THEN 'stored'
        ELSE 'none'
    END as generation_type,
    pg_get_expr(a.attgenerated, a.attrelid) as generation_expression,
    t.typname as data_type,
    CASE WHEN a.attnotnull THEN 'NOT NULL' ELSE 'NULL' END as null_constraint,
    -- Table size information for storage analysis
    pg_size_pretty(pg_total_relation_size(c.oid)) as total_table_size,
    pg_size_pretty(pg_relation_size(c.oid)) as table_size_without_indexes,
    (SELECT COUNT(*) FROM pg_attribute WHERE attrelid = c.oid AND attnum > 0 AND NOT attisdropped) as total_columns,
    -- Storage efficiency calculation
    CASE 
        WHEN a.attgenerated = 'v' THEN 'No storage overhead'
        WHEN a.attgenerated = 's' THEN 'Full storage required'
        ELSE 'N/A'
    END as storage_impact
FROM pg_attribute a
JOIN pg_class c ON c.oid = a.attrelid
JOIN pg_namespace n ON n.oid = c.relnamespace
JOIN pg_type t ON t.oid = a.atttypid
WHERE a.attgenerated IN ('v', 's')
AND n.nspname NOT IN ('information_schema', 'pg_catalog')
ORDER BY n.nspname, c.relname, a.attname;

-- View for generated column performance comparison
CREATE VIEW pg18_generated_column_stats AS
SELECT 
    schema_name,
    table_name,
    COUNT(CASE WHEN generation_type = 'virtual' THEN 1 END) as virtual_count,
    COUNT(CASE WHEN generation_type = 'stored' THEN 1 END) as stored_count,
    COUNT(*) as total_generated_columns,
    -- Storage savings estimation (virtual columns don't use storage)
    CASE 
        WHEN COUNT(CASE WHEN generation_type = 'stored' THEN 1 END) > 0 
        THEN ROUND(
            COUNT(CASE WHEN generation_type = 'virtual' THEN 1 END)::numeric / 
            (COUNT(CASE WHEN generation_type = 'virtual' THEN 1 END) + COUNT(CASE WHEN generation_type = 'stored' THEN 1 END)) * 100, 2
        )
        ELSE 100
    END as virtual_column_percentage,
    total_table_size
FROM pg18_generated_columns
GROUP BY schema_name, table_name, total_table_size
ORDER BY virtual_count DESC;

-- View for I/O method configuration and recommendations
CREATE VIEW pg18_io_configuration AS
SELECT 
    'io_method' as setting_name,
    setting as current_value,
    CASE 
        WHEN setting = 'io_uring' THEN 'Optimal for Linux systems'
        WHEN setting = 'worker_threads' THEN 'Good fallback option'
        WHEN setting = 'mmap' THEN 'Consider upgrading to io_uring'
        ELSE 'Unknown method'
    END as recommendation,
    'PostgreSQL 18 async I/O method configuration' as description
FROM pg_settings WHERE name = 'io_method'

UNION ALL

SELECT 
    'io_combine_limit' as setting_name,
    setting as current_value,
    CASE 
        WHEN setting::int >= 32 THEN 'Good batching configuration'
        WHEN setting::int >= 16 THEN 'Consider increasing to 32'
        ELSE 'Consider increasing for better batching'
    END as recommendation,
    'Number of I/O operations to batch together' as description
FROM pg_settings WHERE name = 'io_combine_limit'

UNION ALL

SELECT 
    'effective_io_concurrency' as setting_name,
    setting as current_value,
    CASE 
        WHEN setting::int >= 16 THEN 'Good concurrency setting'
        WHEN setting::int > 0 THEN 'Consider increasing for better performance'
        ELSE 'Enable I/O concurrency for better performance'
    END as recommendation,
    'Number of concurrent I/O operations per backend' as description
FROM pg_settings WHERE name = 'effective_io_concurrency';

-- View for constraint analysis (including new WITHOUT OVERLAPS)
CREATE VIEW pg18_constraint_analysis AS
SELECT 
    n.nspname as schema_name,
    c.relname as table_name,
    con.conname as constraint_name,
    CASE con.contype
        WHEN 'c' THEN 'CHECK'
        WHEN 'f' THEN 'FOREIGN KEY'
        WHEN 'p' THEN 'PRIMARY KEY'
        WHEN 'u' THEN 'UNIQUE'
        WHEN 't' THEN 'TRIGGER'
        WHEN 'x' THEN 'EXCLUSION'
        ELSE 'OTHER'
    END as constraint_type,
    CASE 
        WHEN con.conenforced THEN 'ENFORCED'
        ELSE 'NOT ENFORCED'
    END as enforcement_status,
    con.condeferrable as deferrable,
    con.condeferred as initially_deferred,
    -- Check for WITHOUT OVERLAPS constraints (new in PG18)
    CASE 
        WHEN pg_get_constraintdef(con.oid) LIKE '%WITHOUT OVERLAPS%' THEN 'YES'
        ELSE 'NO'
    END as has_without_overlaps,
    pg_get_constraintdef(con.oid) as constraint_definition
FROM pg_constraint con
JOIN pg_class c ON c.oid = con.conrelid
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname NOT IN ('information_schema', 'pg_catalog')
ORDER BY n.nspname, c.relname, con.conname;

-- View for connection and session analysis
CREATE VIEW pg18_connection_analysis AS
SELECT 
    state,
    COUNT(*) as connection_count,
    ROUND(AVG(EXTRACT(EPOCH FROM (now() - state_change))), 2) as avg_state_duration_seconds,
    MIN(state_change) as oldest_state_change,
    MAX(state_change) as newest_state_change,
    STRING_AGG(DISTINCT application_name, ', ') as applications
FROM pg_stat_activity 
WHERE state IS NOT NULL
GROUP BY state
ORDER BY connection_count DESC;

-- View for table storage with generated column breakdown
CREATE VIEW pg18_table_storage_analysis AS
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as total_size,
    pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)) as table_size,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)) as index_size,
    -- Generated column counts
    COALESCE(gc.virtual_count, 0) as virtual_generated_columns,
    COALESCE(gc.stored_count, 0) as stored_generated_columns,
    COALESCE(gc.total_generated_columns, 0) as total_generated_columns,
    -- Storage efficiency
    CASE 
        WHEN COALESCE(gc.virtual_count, 0) > 0 AND COALESCE(gc.stored_count, 0) = 0 
        THEN 'Optimized (all virtual)'
        WHEN COALESCE(gc.virtual_count, 0) > COALESCE(gc.stored_count, 0) 
        THEN 'Good (mostly virtual)'
        WHEN COALESCE(gc.stored_count, 0) > 0 AND COALESCE(gc.virtual_count, 0) = 0 
        THEN 'Consider virtual columns'
        ELSE 'No generated columns'
    END as storage_optimization_status
FROM pg_tables pt
LEFT JOIN pg18_generated_column_stats gc ON gc.schema_name = pt.schemaname AND gc.table_name = pt.tablename
WHERE schemaname NOT IN ('information_schema', 'pg_catalog')
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Create a summary view for PostgreSQL 18 features
CREATE VIEW pg18_feature_summary AS
SELECT 
    'Async I/O Configuration' as feature_category,
    'io_method: ' || (SELECT setting FROM pg_settings WHERE name = 'io_method') ||
    ', io_combine_limit: ' || (SELECT setting FROM pg_settings WHERE name = 'io_combine_limit') ||
    ', effective_io_concurrency: ' || (SELECT setting FROM pg_settings WHERE name = 'effective_io_concurrency') as current_status,
    CASE 
        WHEN (SELECT setting FROM pg_settings WHERE name = 'io_method') = 'io_uring' THEN 'Optimal'
        ELSE 'Needs optimization'
    END as optimization_status

UNION ALL

SELECT 
    'Generated Columns' as feature_category,
    'Virtual: ' || COALESCE(SUM(virtual_count), 0)::text || 
    ', Stored: ' || COALESCE(SUM(stored_count), 0)::text ||
    ', Total: ' || COALESCE(SUM(total_generated_columns), 0)::text as current_status,
    CASE 
        WHEN COALESCE(SUM(virtual_count), 0) >= COALESCE(SUM(stored_count), 0) THEN 'Good virtual usage'
        ELSE 'Consider more virtual columns'
    END as optimization_status
FROM pg18_generated_column_stats

UNION ALL

SELECT 
    'Connection Status' as feature_category,
    'Active: ' || COALESCE(SUM(CASE WHEN state = 'active' THEN connection_count END), 0)::text ||
    ', Idle: ' || COALESCE(SUM(CASE WHEN state = 'idle' THEN connection_count END), 0)::text ||
    ', Total: ' || COALESCE(SUM(connection_count), 0)::text as current_status,
    'Normal' as optimization_status
FROM pg18_connection_analysis;

-- Grant permissions
GRANT SELECT ON ALL TABLES IN SCHEMA public TO playground;

\echo 'PostgreSQL 18 monitoring views created successfully!'
\echo 'Available views:'
\echo '  • pg18_io_performance - Async I/O analysis'
\echo '  • pg18_wal_performance - WAL I/O statistics'
\echo '  • pg18_generated_columns - Generated column details'
\echo '  • pg18_generated_column_stats - Generated column statistics'
\echo '  • pg18_io_configuration - I/O configuration analysis'
\echo '  • pg18_constraint_analysis - Constraint analysis including WITHOUT OVERLAPS'
\echo '  • pg18_connection_analysis - Connection and session analysis'
\echo '  • pg18_table_storage_analysis - Table storage with generated column breakdown'
\echo '  • pg18_feature_summary - PostgreSQL 18 feature summary'