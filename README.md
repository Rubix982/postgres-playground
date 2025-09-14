# 🐘 PostgreSQL 18 Playground - Next-Generation Database Features

A comprehensive learning and experimentation platform for **PostgreSQL 18**, focusing on the latest features, performance optimizations, and advanced database capabilities introduced in the newest release.

> **Core Philosophy**: PostgreSQL 18 introduces game-changing features like asynchronous I/O, virtual generated columns, enhanced security, and advanced query optimization that dramatically improve performance and developer experience.

[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18+-336791?logo=postgresql)](https://www.postgresql.org/)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## ✨ Key PostgreSQL 18 Features to Explore

### 🚀 **Performance & I/O Enhancements**
- **Asynchronous I/O Subsystem** - Queue multiple read requests for efficient scans
- **Skip Scans for B-tree Indexes** - Use multi-column indexes more effectively  
- **Improved Hash Joins & GROUP BY** - Better memory usage and performance
- **Parallel GIN Index Creation** - Faster index building

### 🔧 **New SQL Features**
- **Virtual Generated Columns** - Compute values on read (default in PG18)
- **OLD/NEW Support in RETURNING** - Enhanced DML query capabilities
- **WITHOUT OVERLAPS Constraints** - Non-overlapping primary/unique keys
- **NOT ENFORCED Constraints** - Flexible constraint management

### 🛡️ **Security & Authentication**
- **OAuth Authentication Method** - Modern auth integration
- **TLS 1.3 Cipher Suites** - Enhanced encryption options
- **256-bit Cancel Request Keys** - Improved connection security
- **MD5 Password Deprecation** - Migration to stronger auth methods

### 📊 **Monitoring & Observability**
- **Enhanced pg_stat_io** - I/O activity tracking in bytes
- **WAL I/O Monitoring** - Detailed write-ahead log metrics
- **Per-backend Statistics** - Individual backend performance tracking
- **Query ID Improvements** - Better query grouping and analysis

## 🏗️ Repository Structure

```
├── projects/                    # Production-ready PostgreSQL 18 projects
│   ├── async-io-explorer/       # 🚀 Asynchronous I/O performance testing
│   ├── virtual-columns/         # 🔄 Virtual generated columns demo
│   ├── advanced-constraints/    # 🔒 New constraint types and features
│   ├── auth-playground/         # 🛡️ OAuth and modern authentication
│   ├── monitoring-dashboard/    # 📊 pg_stat_* views and observability
│   └── migration-toolkit/       # 🔄 Migration tools and compatibility
├── datasets/                   # Sample data generators and schemas  
│   ├── generators/             # Python/Go scripts for realistic test data
│   ├── samples/               # Generated datasets for testing
│   └── schemas/               # SQL schemas showcasing PG18 features
├── shared/                    # Common utilities and DB connections
├── docker/                    # PostgreSQL 18 Docker configurations
└── docs/                     # Feature documentation and tutorials
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose  
- Make (optional, for convenience commands)

### Setup

1. **Clone and navigate to the repository**

   ```bash
   cd postgres-playground
   ```

2. **Start PostgreSQL 18 stack**

   ```bash
   make docker-up
   # or manually: docker-compose up -d
   ```

3. **Wait for services to be ready**

   ```bash
   # Check PostgreSQL health
   docker exec postgres-playground-pg18 pg_isready

   # Connect to database
   make psql
   ```

4. **Download dependencies**
   ```bash
   make deps
   ```

## 📚 Available Projects

| Project | Focus | Port | Status | Key PG18 Features |
|---------|-------|------|--------|-------------------|
| **[Async I/O Explorer](projects/async-io-explorer/)** | **Performance** | 8084 | 🚧 **In Development** | Asynchronous I/O, skip scans, parallel operations |
| [Virtual Columns](projects/virtual-columns/) | Generated Columns | 8085 | 🚧 **In Development** | Virtual generated columns, computed fields |
| [Advanced Constraints](projects/advanced-constraints/) | Data Integrity | 8086 | 🚧 **In Development** | WITHOUT OVERLAPS, NOT ENFORCED constraints |
| [Auth Playground](projects/auth-playground/) | Security | 8087 | 🚧 **In Development** | OAuth, TLS 1.3, modern authentication |
| [Monitoring Dashboard](projects/monitoring-dashboard/) | Observability | 8088 | 🚧 **In Development** | pg_stat_io, WAL monitoring, query analytics |
| [Migration Toolkit](projects/migration-toolkit/) | Upgrades | 8089 | 🚧 **In Development** | pg_upgrade, compatibility checks, migration tools |

### 🎯 **Philosophy: Deep Feature Exploration**

Each project thoroughly demonstrates specific PostgreSQL 18 features with:
- **Practical Examples** - Real-world usage patterns and scenarios
- **Performance Comparisons** - Before/after benchmarks with PG17
- **Best Practices** - Recommended configurations and usage patterns  
- **Migration Guides** - How to adopt new features in existing applications

## 🛠️ Development Commands

```bash
# Build specific project
make build PROJECT=async-io-explorer

# Run specific project  
make run PROJECT=async-io-explorer

# Test specific project
make test PROJECT=async-io-explorer

# Build all projects
make build-all

# Run all tests
make test-all

# Start development environment
make dev-setup
```

## 🐳 Docker Services

The `docker-compose.yml` includes:

### Core Services
- **PostgreSQL 18** - Latest PostgreSQL with all new features (port 5432)
- **pgAdmin 4** - Web-based PostgreSQL administration (port 8080)
- **Redis** - Caching and session storage (port 6379)

### Monitoring Stack 📊
- **Prometheus** - Metrics collection (port 9090)
- **Grafana** - PostgreSQL dashboards (port 3000)
- **pg_stat_monitor** - Enhanced query analytics
- **pgbouncer** - Connection pooling (port 6432)

### Using Different Stacks

```bash
# Basic PostgreSQL 18 stack
make docker-up

# Full monitoring stack  
make monitoring-up

# Complete stack (PG18 + Monitoring + Analytics)
make full-stack
```

## 🧪 Testing PostgreSQL 18 Features

### Asynchronous I/O Performance Test
```bash
# Test new async I/O subsystem
make test-async-io

# Compare with synchronous I/O
make benchmark-io COMPARISON=sync
```

### Virtual Generated Columns Demo
```bash
# Create virtual generated columns
make demo-virtual-columns

# Performance comparison with stored columns
make benchmark-generated-columns
```

### Advanced Constraints Example
```bash
# Test WITHOUT OVERLAPS constraints
make demo-advanced-constraints

# Validate constraint performance
make test-constraint-performance
```

## 📖 Learning Path

**Beginner → Intermediate → Advanced**

### 🎯 **Recommended Learning Sequence:**

1. **Migration Toolkit** - Understand PG18 compatibility and upgrade process
2. **Virtual Columns** - Learn the new default generated column behavior
3. **Async I/O Explorer** - Master the performance improvements
4. **Advanced Constraints** - Explore new constraint types and capabilities
5. **Auth Playground** - Implement modern authentication methods
6. **Monitoring Dashboard** - Production observability with new pg_stat views

### 📊 **Key Performance Improvements to Explore**

- **10-40% faster bulk operations** with asynchronous I/O
- **Reduced index storage** with skip scans on multi-column B-tree indexes
- **Improved memory efficiency** in hash operations and GROUP BY
- **Enhanced query optimization** with new planner improvements

## 💡 PostgreSQL 18 Highlights

### Most Exciting New Features:

1. **🚀 Asynchronous I/O** - Revolutionary performance improvements for I/O-heavy workloads
2. **🔄 Virtual Generated Columns** - Default behavior change that improves storage efficiency  
3. **🔒 WITHOUT OVERLAPS** - Temporal data constraints made easy
4. **🛡️ OAuth Integration** - Modern authentication without external tools
5. **📊 Enhanced Monitoring** - Granular I/O and performance metrics
6. **⚡ Skip Scans** - Multi-column index efficiency breakthrough

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/pg18-amazing-feature`)
3. Follow PostgreSQL and Go best practices
4. Add comprehensive tests with PG18 feature coverage
5. Document performance improvements and migration notes
6. Commit your changes (`git commit -m 'Add PG18 amazing feature'`)
7. Push to the branch (`git push origin feature/pg18-amazing-feature`)
8. Open a Pull Request

## 📝 Project Ideas

Looking to extend this playground? Consider adding:

- **Time Series with PG18** - Using new I/O improvements for metrics storage
- **JSON Performance** - Testing jsonb improvements and new functions
- **Logical Replication** - Enhanced replication features and generated columns
- **Full Text Search** - Performance improvements in text search capabilities
- **Partitioning Enhancements** - New partitioning features and optimizations

## 📞 Support

- 📚 [PostgreSQL 18 Documentation](https://www.postgresql.org/docs/18/)
- 📋 [PostgreSQL 18 Release Notes](https://www.postgresql.org/docs/18/release-18.html)
- 🐛 [Report Issues](../../issues)
- 💬 [Discussions](../../discussions)

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

**Happy PostgreSQL 18 Exploring!** 🐘✨