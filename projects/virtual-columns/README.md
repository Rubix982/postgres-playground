# 🔄 Virtual Generated Columns - PostgreSQL 18 Storage Revolution

A comprehensive demonstration of PostgreSQL 18's **Virtual Generated Columns** - the new default behavior that computes column values on-the-fly during reads rather than storing them, dramatically reducing storage requirements while maintaining query performance.

## 🎯 What This Demonstrates

PostgreSQL 18 changes the default behavior of generated columns from `STORED` to `VIRTUAL`:

- **Virtual Columns** (NEW DEFAULT): Computed during `SELECT` - no storage cost
- **Stored Columns**: Pre-computed and stored - faster reads, higher storage cost
- **Performance Trade-offs**: When to use each approach
- **Migration Strategies**: Converting between virtual and stored columns

### Key PostgreSQL 18 Changes:

```sql
-- PostgreSQL 18: Virtual is now the default
ALTER TABLE products ADD COLUMN price_with_tax 
  GENERATED ALWAYS AS (price * 1.08) VIRTUAL;  -- Explicit (optional)

ALTER TABLE products ADD COLUMN price_with_tax 
  GENERATED ALWAYS AS (price * 1.08);  -- Virtual by default in PG18

-- Stored columns must be explicitly specified
ALTER TABLE products ADD COLUMN price_with_tax_stored
  GENERATED ALWAYS AS (price * 1.08) STORED;
```

## 🚀 Quick Start

1. **Start PostgreSQL 18:**
   ```bash
   cd postgres-playground
   make docker-up
   ```

2. **Test virtual columns:**
   ```bash
   make test-virtual-columns
   ```

3. **Run the virtual columns explorer:**
   ```bash
   make build PROJECT=virtual-columns
   make run PROJECT=virtual-columns
   ```

4. **Access the web interface:**
   - API: http://localhost:8085/api/v1
   - Dashboard: http://localhost:8085/dashboard
   - Health: http://localhost:8085/health

## 🔬 Features & Endpoints

### Column Management
- `GET /api/v1/columns/virtual` - List all virtual generated columns
- `GET /api/v1/columns/stored` - List all stored generated columns
- `POST /api/v1/columns/create` - Create virtual or stored columns
- `POST /api/v1/columns/convert` - Convert between virtual and stored

### Performance Testing
- `POST /api/v1/performance/read` - Test read performance (virtual vs stored)
- `POST /api/v1/performance/write` - Test write performance impact
- `POST /api/v1/performance/storage` - Compare storage requirements
- `GET /api/v1/performance/benchmark` - Run comprehensive benchmarks

### Storage Analysis
- `GET /api/v1/storage/usage` - Detailed storage usage analysis
- `GET /api/v1/storage/compare` - Compare virtual vs stored storage
- `GET /api/v1/storage/savings` - Calculate storage savings with virtual columns

### Migration Tools
- `POST /api/v1/migrate/to-virtual` - Convert stored columns to virtual
- `POST /api/v1/migrate/to-stored` - Convert virtual columns to stored
- `GET /api/v1/migrate/analyze` - Analyze migration impact

## 📊 Performance Testing Examples

### Create Test Tables with Both Column Types
```bash
curl -X POST http://localhost:8085/api/v1/columns/create \
  -H "Content-Type: application/json" \
  -d '{
    "table_name": "performance_test",
    "base_columns": [
      {"name": "price", "type": "DECIMAL(10,2)"},
      {"name": "quantity", "type": "INTEGER"}
    ],
    "generated_columns": [
      {
        "name": "total_virtual",
        "expression": "price * quantity",
        "type": "VIRTUAL"
      },
      {
        "name": "total_stored", 
        "expression": "price * quantity",
        "type": "STORED"
      }
    ]
  }'
```

### Compare Read Performance
```bash
curl -X POST http://localhost:8085/api/v1/performance/read \
  -H "Content-Type: application/json" \
  -d '{
    "table_name": "performance_test",
    "virtual_column": "total_virtual",
    "stored_column": "total_stored",
    "iterations": 1000,
    "row_count": 100000
  }'
```

Example response:
```json
{
  "test_results": {
    "virtual_column": {
      "avg_time_ms": 2.45,
      "total_time_ms": 2450,
      "rows_per_second": 40816,
      "cpu_usage_percent": 15.2
    },
    "stored_column": {
      "avg_time_ms": 1.89,
      "total_time_ms": 1890,
      "rows_per_second": 52910,
      "cpu_usage_percent": 8.1
    },
    "performance_ratio": "Stored is 29% faster for reads",
    "recommendation": "Use virtual for infrequent access, stored for frequent queries"
  }
}
```

### Storage Usage Comparison
```bash
curl http://localhost:8085/api/v1/storage/compare
```

Example response:
```json
{
  "storage_analysis": {
    "table_size_bytes": 52428800,
    "virtual_columns": {
      "count": 3,
      "storage_bytes": 0,
      "compute_cost": "low"
    },
    "stored_columns": {
      "count": 2, 
      "storage_bytes": 16777216,
      "storage_overhead": "32% of table size"
    },
    "savings": {
      "bytes_saved": 16777216,
      "percentage_saved": 32,
      "estimated_monthly_cost_saving": "$15.40"
    }
  }
}
```

## 💡 Use Case Examples

### E-commerce Product Catalog
```sql
-- Virtual columns for calculated fields
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    base_price DECIMAL(10,2),
    tax_rate DECIMAL(5,4),
    discount_percent DECIMAL(5,2) DEFAULT 0,
    
    -- Virtual generated columns (PG18 default)
    final_price GENERATED ALWAYS AS (
        base_price * (1 - discount_percent/100) * (1 + tax_rate)
    ),
    
    discount_amount GENERATED ALWAYS AS (
        base_price * discount_percent / 100
    ),
    
    tax_amount GENERATED ALWAYS AS (
        base_price * (1 - discount_percent/100) * tax_rate
    )
);
```

### Time Series Aggregations
```sql
-- Store raw data, compute aggregations virtually
CREATE TABLE sensor_readings (
    id SERIAL PRIMARY KEY,
    sensor_id INTEGER,
    temperature DECIMAL(5,2),
    humidity DECIMAL(5,2),
    timestamp TIMESTAMPTZ,
    
    -- Virtual computed fields
    temperature_f GENERATED ALWAYS AS (temperature * 9/5 + 32),
    heat_index GENERATED ALWAYS AS (
        CASE 
            WHEN temperature >= 27 
            THEN temperature + humidity * 0.1
            ELSE temperature 
        END
    ),
    reading_hour GENERATED ALWAYS AS (
        date_trunc('hour', timestamp)
    )
);
```

### User Profile Calculations
```sql
CREATE TABLE user_profiles (
    id SERIAL PRIMARY KEY,
    birth_date DATE,
    height_cm INTEGER,
    weight_kg DECIMAL(5,2),
    
    -- Virtual calculated fields
    age GENERATED ALWAYS AS (
        EXTRACT(YEAR FROM AGE(CURRENT_DATE, birth_date))
    ),
    
    bmi GENERATED ALWAYS AS (
        weight_kg / POWER(height_cm / 100.0, 2)
    ),
    
    bmi_category GENERATED ALWAYS AS (
        CASE 
            WHEN weight_kg / POWER(height_cm / 100.0, 2) < 18.5 THEN 'Underweight'
            WHEN weight_kg / POWER(height_cm / 100.0, 2) < 25 THEN 'Normal'
            WHEN weight_kg / POWER(height_cm / 100.0, 2) < 30 THEN 'Overweight'
            ELSE 'Obese'
        END
    )
);
```

## 🎯 When to Use Virtual vs Stored

### Use Virtual Columns When:
- ✅ Calculations are simple and fast
- ✅ Columns are accessed infrequently  
- ✅ Storage space is a concern
- ✅ Base data changes frequently
- ✅ You want real-time calculations

### Use Stored Columns When:
- ✅ Complex, expensive calculations
- ✅ Columns are accessed very frequently
- ✅ Query performance is critical
- ✅ Base data changes infrequently
- ✅ You can afford the storage cost

## 📈 Performance Characteristics

| Aspect | Virtual Columns | Stored Columns |
|--------|----------------|----------------|
| **Storage** | Zero overhead | Full storage cost |
| **Write Performance** | Faster (no computation) | Slower (must compute) |
| **Read Performance** | Slower (compute on read) | Faster (pre-computed) |
| **Consistency** | Always current | May be stale during updates |
| **Index Support** | Limited | Full support |
| **Memory Usage** | Lower | Higher |

## 🔧 Configuration & Optimization

```yaml
# configs/config.yaml
virtual_columns:
  default_type: "VIRTUAL"  # PG18 default
  performance_monitoring: true
  benchmark_iterations: 100
  
storage_analysis:
  track_usage: true
  estimate_costs: true
  alert_thresholds:
    storage_savings_percent: 20
    performance_degradation_percent: 50

migration:
  auto_analyze: true
  safety_checks: true
  rollback_enabled: true
```

## 🎛️ Web Dashboard Features

The virtual columns dashboard provides:

- **Column Type Comparison** - Side-by-side virtual vs stored performance
- **Storage Usage Visualization** - Real-time storage savings tracking  
- **Performance Metrics** - Read/write performance monitoring
- **Migration Tools** - Safe conversion between column types
- **Cost Analysis** - Storage cost calculations and projections

## 🧪 Migration Testing

### Safe Migration Process
1. **Analyze Current Usage** - Understand access patterns
2. **Test Performance Impact** - Benchmark before/after
3. **Gradual Migration** - Convert columns incrementally  
4. **Monitor and Rollback** - Watch performance and revert if needed

```bash
# Analyze migration candidates
curl http://localhost:8085/api/v1/migrate/analyze

# Test migration impact
curl -X POST http://localhost:8085/api/v1/migrate/to-virtual \
  -d '{"table": "products", "column": "price_with_tax", "dry_run": true}'

# Perform actual migration
curl -X POST http://localhost:8085/api/v1/migrate/to-virtual \
  -d '{"table": "products", "column": "price_with_tax", "confirm": true}'
```

## 📚 Learn More

- [PostgreSQL 18 Generated Columns](https://www.postgresql.org/docs/18/ddl-generated-columns.html)
- [Virtual vs Stored Performance Guide](https://wiki.postgresql.org/wiki/Generated_Columns)
- [Storage Optimization Best Practices](https://www.postgresql.org/docs/18/storage.html)

---

**Revolutionize your PostgreSQL storage with virtual columns!** 🔄🐘