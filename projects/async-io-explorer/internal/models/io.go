package models

import "time"

// IOStatus represents current PostgreSQL I/O configuration
type IOStatus struct {
	IOMethod             string `json:"io_method"`
	IOCombineLimit       int    `json:"io_combine_limit"`
	IOMaxCombineLimit    int    `json:"io_max_combine_limit"`
	EffectiveIOConcurrency int  `json:"effective_io_concurrency"`
	MaintenanceIOConcurrency int `json:"maintenance_io_concurrency"`
}

// IOStats represents I/O statistics from pg_stat_io
type IOStats struct {
	Timestamp    time.Time `json:"timestamp"`
	BackendType  string    `json:"backend_type"`
	ObjectName   string    `json:"object_name"`
	Context      string    `json:"context"`
	Reads        int64     `json:"reads"`
	ReadBytes    int64     `json:"read_bytes"`
	ReadTime     float64   `json:"read_time_ms"`
	Writes       int64     `json:"writes"`
	WriteBytes   int64     `json:"write_bytes"`
	WriteTime    float64   `json:"write_time_ms"`
	Extends      int64     `json:"extends"`
	ExtendBytes  int64     `json:"extend_bytes"`
	ExtendTime   float64   `json:"extend_time_ms"`
}

// BenchmarkRequest represents a benchmark test request
type BenchmarkRequest struct {
	TestType     string `json:"test_type"`     // sequential_read, random_read, etc.
	DataSizeMB   int    `json:"data_size_mb"`
	Iterations   int    `json:"iterations"`
	TableName    string `json:"table_name,omitempty"`
}

// BenchmarkResult represents the result of a benchmark test
type BenchmarkResult struct {
	TestType           string        `json:"test_type"`
	IOMethod           string        `json:"io_method"`
	Duration           time.Duration `json:"duration_ms"`
	RowsProcessed      int64         `json:"rows_processed"`
	BytesRead          int64         `json:"bytes_read"`
	BytesWritten       int64         `json:"bytes_written"`
	OperationsPerSec   float64       `json:"operations_per_sec"`
	ThroughputMBPerSec float64       `json:"throughput_mb_per_sec"`
	CPUUsagePercent    float64       `json:"cpu_usage_percent"`
	Timestamp          time.Time     `json:"timestamp"`
}

// ScanRequest represents a table scan test request
type ScanRequest struct {
	TableSize int    `json:"table_size"`
	TestName  string `json:"test_name"`
	Condition string `json:"condition,omitempty"`
	OrderBy   string `json:"order_by,omitempty"`
}

// ScanResult represents the result of a scan test
type ScanResult struct {
	TestName         string        `json:"test_name"`
	ScanType         string        `json:"scan_type"`
	RowsScanned      int64         `json:"rows_scanned"`
	RowsReturned     int64         `json:"rows_returned"`
	ExecutionTime    time.Duration `json:"execution_time_ms"`
	BuffersHit       int64         `json:"buffers_hit"`
	BuffersRead      int64         `json:"buffers_read"`
	BuffersWritten   int64         `json:"buffers_written"`
	IOReadTime       float64       `json:"io_read_time_ms"`
	IOWriteTime      float64       `json:"io_write_time_ms"`
	Timestamp        time.Time     `json:"timestamp"`
}

// IOConfig represents I/O configuration settings
type IOConfig struct {
	IOMethod                 string `json:"io_method" yaml:"io_method"`
	IOCombineLimit          int    `json:"io_combine_limit" yaml:"io_combine_limit"`
	IOMaxCombineLimit       int    `json:"io_max_combine_limit" yaml:"io_max_combine_limit"`
	EffectiveIOConcurrency  int    `json:"effective_io_concurrency" yaml:"effective_io_concurrency"`
	MaintenanceIOConcurrency int    `json:"maintenance_io_concurrency" yaml:"maintenance_io_concurrency"`
}

// OptimizationRecommendation represents a configuration recommendation
type OptimizationRecommendation struct {
	Parameter     string  `json:"parameter"`
	CurrentValue  string  `json:"current_value"`
	RecommendedValue string `json:"recommended_value"`
	Reason        string  `json:"reason"`
	Impact        string  `json:"impact"`
	Priority      string  `json:"priority"` // high, medium, low
}

// SystemInfo represents system information relevant to I/O performance
type SystemInfo struct {
	PostgreSQLVersion    string `json:"postgresql_version"`
	OperatingSystem      string `json:"operating_system"`
	CPUCores            int    `json:"cpu_cores"`
	MemoryGB            int    `json:"memory_gb"`
	StorageType         string `json:"storage_type"`
	AsyncIOSupported    bool   `json:"async_io_supported"`
	IOUringSupported    bool   `json:"io_uring_supported"`
}