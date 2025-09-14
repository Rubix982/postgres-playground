package models

import "time"

// ColumnInfo represents information about a database column
type ColumnInfo struct {
	SchemaName     string `json:"schema_name"`
	TableName      string `json:"table_name"`
	ColumnName     string `json:"column_name"`
	DataType       string `json:"data_type"`
	GenerationType string `json:"generation_type"` // virtual, stored, or none
	Expression     string `json:"expression,omitempty"`
	IsNullable     bool   `json:"is_nullable"`
	StorageSize    int64  `json:"storage_size_bytes,omitempty"`
}

// CreateColumnRequest represents a request to create columns
type CreateColumnRequest struct {
	TableName     string         `json:"table_name" binding:"required"`
	BaseColumns   []BaseColumn   `json:"base_columns,omitempty"`
	GeneratedColumns []GeneratedColumn `json:"generated_columns" binding:"required"`
}

// BaseColumn represents a regular table column
type BaseColumn struct {
	Name     string `json:"name" binding:"required"`
	DataType string `json:"type" binding:"required"`
	NotNull  bool   `json:"not_null,omitempty"`
	Default  string `json:"default,omitempty"`
}

// GeneratedColumn represents a generated column
type GeneratedColumn struct {
	Name       string `json:"name" binding:"required"`
	Expression string `json:"expression" binding:"required"`
	Type       string `json:"type"` // VIRTUAL or STORED
}

// ConvertColumnRequest represents a request to convert between virtual and stored
type ConvertColumnRequest struct {
	SchemaName string `json:"schema_name,omitempty"`
	TableName  string `json:"table_name" binding:"required"`
	ColumnName string `json:"column_name" binding:"required"`
	TargetType string `json:"target_type" binding:"required"` // VIRTUAL or STORED
	DryRun     bool   `json:"dry_run,omitempty"`
	Confirm    bool   `json:"confirm,omitempty"`
}

// PerformanceTestRequest represents a performance test request
type PerformanceTestRequest struct {
	TableName      string `json:"table_name" binding:"required"`
	VirtualColumn  string `json:"virtual_column,omitempty"`
	StoredColumn   string `json:"stored_column,omitempty"`
	Iterations     int    `json:"iterations,omitempty"`
	RowCount       int    `json:"row_count,omitempty"`
	TestType       string `json:"test_type,omitempty"` // read, write, mixed
}

// PerformanceResult represents performance test results
type PerformanceResult struct {
	TestType        string        `json:"test_type"`
	ColumnType      string        `json:"column_type"` // virtual or stored
	ColumnName      string        `json:"column_name"`
	ExecutionTime   time.Duration `json:"execution_time_ms"`
	RowsProcessed   int64         `json:"rows_processed"`
	RowsPerSecond   float64       `json:"rows_per_second"`
	CPUUsage        float64       `json:"cpu_usage_percent,omitempty"`
	MemoryUsage     float64       `json:"memory_usage_mb,omitempty"`
	Timestamp       time.Time     `json:"timestamp"`
}

// ComparisonResult represents a comparison between virtual and stored columns
type ComparisonResult struct {
	VirtualResult  PerformanceResult `json:"virtual_result"`
	StoredResult   PerformanceResult `json:"stored_result"`
	SpeedRatio     float64           `json:"speed_ratio"`
	Winner         string            `json:"winner"`
	Recommendation string            `json:"recommendation"`
}

// StorageAnalysis represents storage usage analysis
type StorageAnalysis struct {
	TableSizeBytes        int64   `json:"table_size_bytes"`
	VirtualColumns        int     `json:"virtual_columns"`
	StoredColumns         int     `json:"stored_columns"`
	EstimatedSavingsBytes int64   `json:"estimated_savings_bytes"`
	SavingsPercent        float64 `json:"savings_percent"`
	StorageEfficiency     string  `json:"storage_efficiency"`
}

// MigrationAnalysis represents migration impact analysis
type MigrationAnalysis struct {
	TableName              string        `json:"table_name"`
	CurrentVirtualColumns  int           `json:"current_virtual_columns"`
	CurrentStoredColumns   int           `json:"current_stored_columns"`
	MigrationCandidates    []ColumnInfo  `json:"migration_candidates"`
	EstimatedImpact        ImpactAnalysis `json:"estimated_impact"`
	Recommendations        []string      `json:"recommendations"`
}

// ImpactAnalysis represents the impact of a migration
type ImpactAnalysis struct {
	ReadPerformanceChange   float64 `json:"read_performance_change_percent"`
	WritePerformanceChange  float64 `json:"write_performance_change_percent"`
	StorageChange           int64   `json:"storage_change_bytes"`
	IndexImpact             string  `json:"index_impact"`
	ReplicationImpact       string  `json:"replication_impact"`
}

// WritePerformanceTest represents write performance test parameters
type WritePerformanceRequest struct {
	RowCount     int  `json:"row_count,omitempty"`
	TestVirtual  bool `json:"test_virtual"`
	TestStored   bool `json:"test_stored"`
	BatchSize    int  `json:"batch_size,omitempty"`
}

// StorageComparisonRequest represents storage comparison parameters
type StorageComparisonRequest struct {
	SchemaName string   `json:"schema_name,omitempty"`
	TableNames []string `json:"table_names,omitempty"`
	IncludeIndexes bool `json:"include_indexes,omitempty"`
}