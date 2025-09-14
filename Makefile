.PHONY: help build test clean run docker-up docker-down psql pg18-demo monitoring-up full-stack

# Default project if not specified - focus on async-io-explorer for PG18
PROJECT ?= async-io-explorer

help: ## Show this help message
	@echo '🐘 PostgreSQL 18 Playground - Next-Generation Database Features'
	@echo ''
	@echo 'Usage: make [target] [PROJECT=project-name]'
	@echo 'Default PROJECT: async-io-explorer (PostgreSQL 18 async I/O focus)'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build specific project (default: async-io-explorer)
	@echo "Building $(PROJECT)..."
	@cd projects/$(PROJECT) && go build -v -o ../../bin/$(PROJECT) ./cmd/

build-all: ## Build all projects
	@echo "Building all projects..."
	@for project in $$(ls projects/ 2>/dev/null || echo ""); do \
		if [ -d "projects/$$project" ]; then \
			echo "Building $$project..."; \
			cd projects/$$project && go build -v -o ../../bin/$$project ./cmd/ && cd ../..; \
		fi; \
	done

test: ## Run tests for specific project
	@echo "Testing $(PROJECT)..."
	@cd projects/$(PROJECT) && go test -v ./...

test-all: ## Run tests for all projects
	@echo "Running tests for all projects..."
	@go test -v ./...

coverage: ## Generate coverage report for specific project
	@echo "Generating coverage for $(PROJECT)..."
	@mkdir -p coverage
	@cd projects/$(PROJECT) && go test -coverprofile=../../coverage/$(PROJECT).out ./...
	@go tool cover -html=coverage/$(PROJECT).out -o coverage/$(PROJECT).html

run: ## Run specific project
	@echo "Running $(PROJECT)..."
	@./bin/$(PROJECT)

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/ coverage/
	@go clean -cache

# Docker Commands
docker-up: ## Start PostgreSQL 18 stack
	@echo "🐘 Starting PostgreSQL 18 stack..."
	@docker-compose up -d postgres18 pgadmin redis
	@echo "⏳ Waiting for PostgreSQL 18 to be ready..."
	@timeout 60 sh -c 'until docker exec postgres-playground-pg18 pg_isready -U playground -d postgres_playground; do sleep 2; done'
	@echo "✅ PostgreSQL 18 is ready!"
	@echo ""
	@echo "🎯 Services Available:"
	@echo "  • PostgreSQL 18: localhost:5432 (playground/playground123)"
	@echo "  • pgAdmin: http://localhost:8080 (admin@postgres-playground.local/playground123)"
	@echo "  • Redis: localhost:6379"

docker-down: ## Stop PostgreSQL 18 stack
	@echo "Stopping PostgreSQL 18 stack..."
	@docker-compose down

docker-logs: ## Show PostgreSQL 18 logs
	@docker-compose logs -f postgres18

psql: ## Connect to PostgreSQL 18 database
	@echo "🐘 Connecting to PostgreSQL 18..."
	@docker exec -it postgres-playground-pg18 psql -U playground -d postgres_playground

# PostgreSQL 18 Feature Testing
pg18-demo: docker-up ## Quick demo of PostgreSQL 18 features
	@echo "🎯 PostgreSQL 18 Features Demo"
	@echo "⏳ Waiting for database to be ready..."
	@sleep 5
	@echo ""
	@echo "🔬 Testing Virtual Generated Columns..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT name, price, price_with_tax AS virtual_column, price_with_tax_stored AS stored_column FROM products LIMIT 3;"
	@echo ""
	@echo "🔬 Testing new UUID v7 (temporally sortable)..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT uuidv7() AS uuid_v7_sample;"
	@echo ""
	@echo "🔬 Testing new array functions..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT integers AS original, array_sort(integers) AS sorted, array_reverse(integers) AS reversed FROM data_arrays LIMIT 1;"
	@echo ""
	@echo "🔬 Testing WITHOUT OVERLAPS constraints..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT room_id, booking_period, guest_name FROM room_bookings;"
	@echo ""
	@echo "🔬 Testing enhanced EXTRACT with WEEK..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT EXTRACT(WEEK FROM NOW()) AS current_week, EXTRACT(QUARTER FROM NOW()) AS current_quarter;"

test-async-io: docker-up ## Test PostgreSQL 18 async I/O performance
	@echo "⚡ Testing PostgreSQL 18 Asynchronous I/O..."
	@echo "📊 Current I/O method setting:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SHOW io_method;"
	@echo ""
	@echo "📊 Async I/O statistics:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT * FROM pg18_async_io_stats LIMIT 10;"

test-virtual-columns: docker-up ## Test virtual vs stored generated columns performance
	@echo "🔄 Testing Virtual vs Stored Generated Columns..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT * FROM compare_virtual_stored_performance();"

test-constraints: docker-up ## Test new constraint features
	@echo "🔒 Testing PostgreSQL 18 Constraint Features..."
	@echo "Testing WITHOUT OVERLAPS constraint..."
	@echo "Attempting to insert overlapping booking (should fail):"
	@-docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"INSERT INTO room_bookings (room_id, booking_period, guest_name) VALUES (101, '[2025-08-01 15:00, 2025-08-01 17:00)', 'Test User');" 2>/dev/null || echo "✅ Overlap prevented correctly!"
	@echo ""
	@echo "Testing NOT ENFORCED constraint..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"INSERT INTO user_profiles (username, email, age) VALUES ('test', 'invalid-email', 25);" && echo "✅ NOT ENFORCED constraint allows invalid data"

# Monitoring Commands
monitoring-up: ## Start full monitoring stack (Prometheus + Grafana)
	@echo "📊 Starting PostgreSQL 18 monitoring stack..."
	@docker-compose --profile monitoring up -d
	@echo "✅ Monitoring services started!"
	@echo ""
	@echo "📊 Grafana: http://localhost:3000 (admin/playground123)"
	@echo "🎯 Prometheus: http://localhost:9090"
	@echo "🚨 AlertManager: http://localhost:9093"

monitoring-down: ## Stop monitoring stack
	@echo "Stopping monitoring stack..."
	@docker-compose --profile monitoring down

monitoring-status: ## Check monitoring services status
	@echo "📊 PostgreSQL 18 Monitoring Status:"
	@echo ""
	@echo "🔍 Prometheus:"
	@curl -s http://localhost:9090/api/v1/query?query=up | jq '.data.result[] | {job: .metric.job, status: .value[1]}' 2>/dev/null || echo "❌ Prometheus not responding"
	@echo ""
	@echo "🔍 Grafana:"
	@curl -s http://localhost:3000/api/health | jq '.' 2>/dev/null || echo "❌ Grafana not responding"
	@echo ""
	@echo "🔍 PostgreSQL 18 Metrics:"
	@echo "  Database connections: $$(docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -t -c 'SELECT count(*) FROM pg_stat_activity;' 2>/dev/null | xargs || echo '0')"

performance-stack: ## Start performance monitoring stack
	@echo "⚡ Starting PostgreSQL 18 performance monitoring..."
	@docker-compose --profile performance --profile monitoring up -d
	@echo "✅ Performance stack ready!"

full-stack: ## Start complete stack (PG18 + Monitoring + Performance)
	@echo "🚀 Starting complete PostgreSQL 18 playground stack..."
	@docker-compose --profile monitoring --profile performance up -d
	@echo "✅ Full stack ready!"
	@echo ""
	@echo "🎯 Services Available:"
	@echo "  • PostgreSQL 18: localhost:5432"
	@echo "  • pgAdmin: http://localhost:8080"
	@echo "  • Grafana: http://localhost:3000 (admin/playground123)"
	@echo "  • Prometheus: http://localhost:9090"
	@echo "  • AlertManager: http://localhost:9093"
	@echo ""
	@echo "🔧 Next Steps:"
	@echo "  make pg18-demo               # Test PostgreSQL 18 features"
	@echo "  make test-async-io           # Test async I/O performance"
	@echo "  make monitoring-status       # Check monitoring health"

# Code Quality
lint: ## Run linter
	@golangci-lint run ./...

fmt: ## Format code
	@go fmt ./...

mod-tidy: ## Tidy go modules
	@go mod tidy

deps: ## Download dependencies
	@go mod download

# Project Creation
init-project: ## Initialize new project (usage: make init-project PROJECT=new-project-name)
	@echo "Creating new PostgreSQL 18 project: $(PROJECT)"
	@mkdir -p projects/$(PROJECT)/cmd projects/$(PROJECT)/internal projects/$(PROJECT)/pkg
	@mkdir -p bin coverage

# Development helpers
dev-setup: docker-up deps ## Setup development environment
	@echo "PostgreSQL 18 development environment ready!"

dev-reset: docker-down clean docker-up ## Reset development environment
	@echo "PostgreSQL 18 development environment reset!"

# PostgreSQL 18 Specific Features
benchmark-io: docker-up ## Benchmark async I/O vs synchronous I/O
	@echo "📊 Benchmarking PostgreSQL 18 I/O Methods..."
	@echo "Current I/O method:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c "SHOW io_method;"
	@echo ""
	@echo "Running large table scan benchmark..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"\\timing on; SELECT count(*) FROM generate_series(1, 1000000) x;"

benchmark-generated-columns: docker-up ## Benchmark virtual vs stored generated columns
	@echo "🔄 Benchmarking Generated Columns (Virtual vs Stored)..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"\\timing on; SELECT avg(price_with_tax) FROM products;"
	@echo ""
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"\\timing on; SELECT avg(price_with_tax_stored) FROM products;"

demo-skip-scans: docker-up ## Demonstrate B-tree skip scans
	@echo "⚡ Demonstrating PostgreSQL 18 B-tree Skip Scans..."
	@echo "Creating test data for skip scan demo..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"INSERT INTO products (name, price) SELECT 'Product ' || i, random() * 1000 FROM generate_series(1, 10000) i;"
	@echo ""
	@echo "Query using skip scan (second column only):"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM products WHERE price > 500 ORDER BY price LIMIT 10;"

status: ## Show PostgreSQL 18 service status
	@echo "📊 PostgreSQL 18 Service Status:"
	@echo ""
	@echo "🔍 PostgreSQL 18:"
	@docker exec postgres-playground-pg18 pg_isready -U playground -d postgres_playground && echo "✅ Ready" || echo "❌ Not ready"
	@echo ""
	@echo "🔍 Connection count:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -t -c 'SELECT count(*) AS active_connections FROM pg_stat_activity;' 2>/dev/null | xargs || echo "❌ Cannot connect"
	@echo ""
	@echo "🔍 Database size:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -t -c 'SELECT pg_size_pretty(pg_database_size(current_database()));' 2>/dev/null | xargs || echo "❌ Cannot connect"

# Feature-specific project commands
run-async-io-explorer: ## Run Async I/O Explorer specifically
	@echo "⚡ Starting PostgreSQL 18 Async I/O Explorer..."
	@echo "📍 API: http://localhost:8084/api/v1"
	@echo "📍 Health: http://localhost:8084/health"
	@make run PROJECT=async-io-explorer

run-virtual-columns: ## Run Virtual Columns demo
	@echo "🔄 Starting Virtual Generated Columns Demo..."
	@echo "📍 API: http://localhost:8085/api/v1"
	@make run PROJECT=virtual-columns

playground-setup: ## Complete playground setup for PostgreSQL 18 exploration
	@echo "🏗️  Setting up PostgreSQL 18 Playground..."
	@make docker-up
	@echo "⏳ Waiting for services..."
	@sleep 10
	@echo ""
	@echo "✅ Setup complete! Next steps:"
	@echo "1. make pg18-demo               # Demo PostgreSQL 18 features"
	@echo "2. make test-async-io          # Test async I/O performance"
	@echo "3. make test-virtual-columns   # Test generated columns"
	@echo "4. make benchmark-io           # Benchmark I/O improvements"
	@echo "5. Open http://localhost:8080 for pgAdmin interface"

# Dataset Generation (PostgreSQL focused)
generate-pg-dataset: ## Generate PostgreSQL-specific test dataset
	@echo "📝 Generating PostgreSQL test dataset..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"INSERT INTO products (name, price, tax_rate) SELECT 'Product ' || i, random() * 2000 + 10, 0.05 + random() * 0.10 FROM generate_series(1, 50000) i;"
	@echo "✅ Generated 50,000 products for testing"

generate-time-series: ## Generate time series data for async I/O testing
	@echo "📊 Generating time series data..."
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"CREATE TABLE IF NOT EXISTS time_series_data (id SERIAL, timestamp TIMESTAMPTZ, value NUMERIC, metadata JSONB);"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"INSERT INTO time_series_data (timestamp, value, metadata) SELECT NOW() - (i || ' minutes')::INTERVAL, random() * 100, jsonb_build_object('sensor_id', i % 100, 'location', 'zone_' || (i % 10)) FROM generate_series(1, 100000) i;"
	@echo "✅ Generated 100,000 time series records"

# PostgreSQL 18 specific analysis
analyze-pg18-features: docker-up ## Analyze PostgreSQL 18 feature usage and performance
	@echo "🔬 Analyzing PostgreSQL 18 Features..."
	@echo ""
	@echo "📊 Virtual Generated Columns Performance:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"EXPLAIN (ANALYZE, BUFFERS) SELECT name, price_with_tax FROM products LIMIT 1000;"
	@echo ""
	@echo "📊 I/O Statistics:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT backend_type, reads, read_bytes, writes, write_bytes FROM pg_stat_io WHERE reads > 0 OR writes > 0;"
	@echo ""
	@echo "📊 WAL Statistics:"
	@docker exec postgres-playground-pg18 psql -U playground -d postgres_playground -c \
		"SELECT wal_records, wal_bytes, wal_buffers_full FROM pg_stat_wal;"