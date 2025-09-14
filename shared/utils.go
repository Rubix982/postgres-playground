package shared

import (
	"fmt"
	"time"
)

// FormatDuration formats a duration in a human-readable way
func FormatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return fmt.Sprintf("%.2fns", float64(d.Nanoseconds()))
	}
	if d < time.Millisecond {
		return fmt.Sprintf("%.2fμs", float64(d.Microseconds()))
	}
	if d < time.Second {
		return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1e6)
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

// FormatBytes formats byte count in human-readable format
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// CalculatePercentage calculates percentage with precision
func CalculatePercentage(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}

// CalculateRatio calculates ratio between two values
func CalculateRatio(a, b float64) string {
	if b == 0 {
		return "∞"
	}
	ratio := a / b
	if ratio > 1 {
		return fmt.Sprintf("%.2fx faster", ratio)
	} else if ratio < 1 {
		return fmt.Sprintf("%.2fx slower", 1/ratio)
	}
	return "equal"
}

// PostgreSQL18Info contains information about PostgreSQL 18 features
type PostgreSQL18Info struct {
	Version                    string
	AsyncIOSupported          bool
	IOMethod                  string
	VirtualColumnsDefault     bool
	WithoutOverlapsSupported  bool
	OAuthSupported           bool
	EnhancedMonitoring       bool
}

// PostgreSQL18Features returns information about available PostgreSQL 18 features
func PostgreSQL18Features() PostgreSQL18Info {
	return PostgreSQL18Info{
		Version:                   "18.0",
		AsyncIOSupported:         true,
		IOMethod:                 "io_uring",
		VirtualColumnsDefault:    true,
		WithoutOverlapsSupported: true,
		OAuthSupported:          true,
		EnhancedMonitoring:      true,
	}
}

// BenchmarkResult represents a generic benchmark result
type BenchmarkResult struct {
	TestName         string        `json:"test_name"`
	Duration         time.Duration `json:"duration"`
	OperationsPerSec float64       `json:"operations_per_sec"`
	RowsProcessed    int64         `json:"rows_processed"`
	BytesProcessed   int64         `json:"bytes_processed"`
	ErrorRate        float64       `json:"error_rate"`
	Metadata         map[string]interface{} `json:"metadata"`
}

// ComparisonResult represents a comparison between two benchmark results
type ComparisonResult struct {
	Test1          BenchmarkResult `json:"test1"`
	Test2          BenchmarkResult `json:"test2"`
	SpeedupRatio   float64         `json:"speedup_ratio"`
	Winner         string          `json:"winner"`
	Recommendation string          `json:"recommendation"`
}

// CompareBenchmarks compares two benchmark results
func CompareBenchmarks(result1, result2 BenchmarkResult, test1Name, test2Name string) ComparisonResult {
	var speedupRatio float64
	var winner string
	var recommendation string

	if result2.Duration.Seconds() > 0 {
		speedupRatio = result2.Duration.Seconds() / result1.Duration.Seconds()
	}

	if result1.Duration < result2.Duration {
		winner = test1Name
		recommendation = fmt.Sprintf("%s is %.2fx faster than %s", test1Name, speedupRatio, test2Name)
	} else if result2.Duration < result1.Duration {
		winner = test2Name
		recommendation = fmt.Sprintf("%s is %.2fx faster than %s", test2Name, 1/speedupRatio, test1Name)
	} else {
		winner = "tie"
		recommendation = "Both methods perform similarly"
	}

	return ComparisonResult{
		Test1:          result1,
		Test2:          result2,
		SpeedupRatio:   speedupRatio,
		Winner:         winner,
		Recommendation: recommendation,
	}
}

// GenerateTestData represents configuration for test data generation
type GenerateTestData struct {
	TableName   string
	RowCount    int
	IncludeText bool
	IncludeJSON bool
	Seed        int64
}

// StorageStats represents storage statistics
type StorageStats struct {
	TableSizeBytes    int64   `json:"table_size_bytes"`
	IndexSizeBytes    int64   `json:"index_size_bytes"`
	TotalSizeBytes    int64   `json:"total_size_bytes"`
	RowCount          int64   `json:"row_count"`
	AvgRowSizeBytes   float64 `json:"avg_row_size_bytes"`
	Bloat             float64 `json:"bloat_percent"`
}

// PerformanceMetrics represents performance metrics
type PerformanceMetrics struct {
	CPUUsagePercent    float64 `json:"cpu_usage_percent"`
	MemoryUsageMB      float64 `json:"memory_usage_mb"`
	IOReadsPerSec      float64 `json:"io_reads_per_sec"`
	IOWritesPerSec     float64 `json:"io_writes_per_sec"`
	BufferHitRatio     float64 `json:"buffer_hit_ratio"`
	QueriesPerSec      float64 `json:"queries_per_sec"`
	AvgQueryTimeMS     float64 `json:"avg_query_time_ms"`
}