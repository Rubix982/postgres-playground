# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a PostgreSQL 18 playground repository for building practical, production-ready projects that explore PostgreSQL 18's revolutionary new features in depth. The goal is to create complete, reusable projects that demonstrate real-world PostgreSQL 18 usage patterns, from basic new features to advanced performance optimizations.

### Project Goals
- Build comprehensive PostgreSQL 18 examples and tutorials
- Create production-ready projects that people can use and learn from
- Explore advanced PG18 features: async I/O, virtual columns, enhanced constraints, new auth methods
- Demonstrate best practices for PostgreSQL 18 integration with Go applications
- Provide complete project templates for common PostgreSQL 18 use cases

## Development Commands

Based on the project configuration:

### Core Commands

- **Start PostgreSQL 18**: `make docker-up`
- **Connect to Database**: `make psql`
- **Test PG18 Features**: `make pg18-demo`
- **Build All Projects**: `make build-all`
- **Test All Projects**: `make test-all`
- **Build Specific Project**: `make build PROJECT=async-io-explorer`
- **Test Specific Project**: `make test PROJECT=async-io-explorer`
- **Run Project**: `make run PROJECT=async-io-explorer`
- **Linting**: `golangci-lint run ./...`
- **Formatting**: `go fmt ./...`

### PostgreSQL 18 Specific Commands

- **Test Async I/O**: `make test-async-io`
- **Test Virtual Columns**: `make test-virtual-columns`
- **Test New Constraints**: `make test-constraints`
- **Benchmark I/O Performance**: `make benchmark-io`
- **Analyze PG18 Features**: `make analyze-pg18-features`

## Architecture

### Technology Stack

- **Language**: Go 1.21+
- **Database**: PostgreSQL 18 (with all new features enabled)
- **Framework**: Gin (HTTP server)
- **Testing**: Go testing framework
- **Build Tool**: make
- **Package Manager**: go mod
- **Containerization**: docker
- **Monitoring**: Prometheus, Grafana

### Project Structure

The repository is organized as a PostgreSQL 18 playground with multiple project examples:

- `projects/` - Individual PostgreSQL 18 project examples
  - `async-io-explorer/` - Asynchronous I/O performance testing and benchmarking
  - `virtual-columns/` - Virtual generated columns demonstration and migration tools
  - `advanced-constraints/` - WITHOUT OVERLAPS and NOT ENFORCED constraints
  - `auth-playground/` - OAuth authentication and modern security features
  - `monitoring-dashboard/` - pg_stat_* views and observability enhancements
  - `migration-toolkit/` - PostgreSQL 18 upgrade and compatibility tools
- `shared/` - Common utilities and database connections
- `docker/` - Docker configurations for PostgreSQL 18 with optimized settings
- `docs/` - Documentation and tutorials for each PostgreSQL 18 feature

### Key Patterns

- **Config files**: `*.yaml`, `*.yml`, `*.json`, `Makefile`, `Dockerfile`
- **Test files**: `*_test.go`
- **SQL files**: `*.sql` (initialization, migrations, examples)
- **Docker configs**: `docker-compose.yml`, `docker/*/`

## PostgreSQL 18 Features Focus

### Primary Features to Explore

1. **Asynchronous I/O Subsystem**
   - `io_method` configuration (io_uring, worker_threads)
   - Performance improvements in sequential scans, VACUUM, bulk operations
   - Real-time I/O monitoring with enhanced pg_stat_io

2. **Virtual Generated Columns (Default)**
   - Storage vs computation trade-offs
   - Migration from stored to virtual columns
   - Performance implications and use cases

3. **Enhanced Constraints**
   - WITHOUT OVERLAPS constraints for temporal data  
   - NOT ENFORCED constraints for migration scenarios
   - Performance impact and usage patterns

4. **Security Enhancements**
   - OAuth authentication method
   - TLS 1.3 cipher suites
   - MD5 password deprecation warnings

5. **Monitoring Improvements**
   - Enhanced pg_stat_io with byte-level metrics
   - WAL I/O activity tracking
   - Per-backend statistics and memory context monitoring

## Code Quality Requirements

### Testing

- **Minimum coverage**: 70%
- **Target coverage**: 85%
- **Database integration tests**: Required for all database operations
- **Performance benchmarks**: Required for performance-related features
- **Feature compatibility tests**: Test PG18 vs PG17 differences

### Code Standards

- **Naming conventions**:
  - Functions/variables: camelCase
  - Constants: UPPER_SNAKE_CASE
  - Types/interfaces: PascalCase
  - Packages: lowercase
- **Max function length**: 100 lines
- **Database connections**: Always use connection pooling
- **Error handling**: Comprehensive error handling with context
- **Documentation**: Required (godoc format) especially for PG18 features

## PostgreSQL 18 Configuration

### Recommended Settings for Development

```sql
-- Async I/O settings
SET io_method = 'io_uring';
SET io_combine_limit = 32;
SET io_max_combine_limit = 128;
SET effective_io_concurrency = 16;
SET maintenance_io_concurrency = 16;

-- Enhanced monitoring
SET track_wal_io_timing = on;
SET track_cost_delay_timing = on;

-- Performance optimizations
SET shared_buffers = '256MB';
SET effective_cache_size = '1GB';
SET work_mem = '16MB';
```

### Feature Testing Requirements

- **Async I/O**: Benchmark against synchronous I/O methods
- **Virtual Columns**: Compare storage usage and read performance vs stored columns
- **Constraints**: Test constraint enforcement and performance impact
- **Authentication**: Test OAuth integration and TLS 1.3 connectivity
- **Monitoring**: Validate new pg_stat_* metrics and views

## Security

- **Database credentials**: Use environment variables or secure configs
- **Connection security**: Enable TLS 1.3 where possible
- **Authentication**: Implement OAuth examples, avoid MD5 passwords
- **Secret scanning**: Enabled for database credentials and auth tokens

## Development Environment

- **Environment**: PostgreSQL 18 with Docker
- **Debug mode**: Enabled with comprehensive logging
- **Log level**: debug for development, info for production
- **Connection pooling**: Required for all database operations
- **Hot reload**: Enabled for rapid development

## Database

- **Migration directory**: `docker/postgres18/init/`
- **Connection timeout**: 30s
- **Query timeout**: 60s
- **Slow query detection**: Enabled (log_min_duration_statement = 1000ms)
- **Connection pooling**: pgbouncer available on port 6432

## Monitoring & Deployment

- **Health check endpoints**: `/health` (with PostgreSQL 18 version info)
- **Monitoring tools**: Prometheus, Grafana, PostgreSQL 18 exporters
- **Container registry**: docker.io
- **Performance metrics**: Track PostgreSQL 18 specific improvements

## PostgreSQL 18 Specific Guidelines

### When Working with Async I/O
- Always benchmark against synchronous methods
- Monitor pg_stat_io for real-time performance metrics
- Test with various workload types (sequential, bitmap, bulk)
- Document performance improvements with specific percentages

### When Working with Virtual Columns
- Compare storage usage between virtual and stored columns
- Test read performance implications
- Provide migration strategies from stored to virtual
- Document when to use each approach

### When Working with New Constraints
- Test constraint performance impact
- Provide real-world examples (temporal data, data validation)
- Document migration strategies for existing applications

### When Working with Authentication
- Implement OAuth examples with real providers
- Test TLS 1.3 connectivity
- Document migration from MD5 passwords
- Provide security best practices

## Learning Resources

- **PostgreSQL 18 Release Notes**: Essential reading for all contributors
- **Performance benchmarking**: Compare PG18 vs PG17 performance
- **Feature documentation**: Each project should link to official PG18 docs
- **Migration guides**: Provide upgrade paths from earlier versions