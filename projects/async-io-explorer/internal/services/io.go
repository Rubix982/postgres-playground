package services

import (
	"database/sql"
	"fmt"
	"time"

	"async-io-explorer/internal/models"
)

type IOService struct {
	db *sql.DB
}

func NewIOService(db *sql.DB) *IOService {
	return &IOService{db: db}
}

// GetIOStatus retrieves current PostgreSQL I/O configuration
func (s *IOService) GetIOStatus() (*models.IOStatus, error) {
	status := &models.IOStatus{}
	
	// Query PostgreSQL configuration
	queries := map[string]*int{
		"SHOW io_method": nil,
		"SHOW io_combine_limit": &status.IOCombineLimit,
		"SHOW io_max_combine_limit": &status.IOMaxCombineLimit,
		"SHOW effective_io_concurrency": &status.EffectiveIOConcurrency,
		"SHOW maintenance_io_concurrency": &status.MaintenanceIOConcurrency,
	}
	
	// Get io_method separately as it's a string
	var ioMethod string
	err := s.db.QueryRow("SHOW io_method").Scan(&ioMethod)
	if err != nil {
		return nil, fmt.Errorf("failed to get io_method: %w", err)
	}
	status.IOMethod = ioMethod
	
	// Get numeric settings
	for query, target := range queries {
		if target != nil {
			err := s.db.QueryRow(query).Scan(target)
			if err != nil {
				return nil, fmt.Errorf("failed to execute %s: %w", query, err)
			}
		}
	}
	
	return status, nil
}

// GetIOStats retrieves current I/O statistics from pg_stat_io
func (s *IOService) GetIOStats() ([]models.IOStats, error) {
	query := `
		SELECT 
			backend_type,
			COALESCE(object_name, '') as object_name,
			context,
			COALESCE(reads, 0) as reads,
			COALESCE(read_bytes, 0) as read_bytes,
			COALESCE(read_time, 0) as read_time,
			COALESCE(writes, 0) as writes,
			COALESCE(write_bytes, 0) as write_bytes,
			COALESCE(write_time, 0) as write_time,
			COALESCE(extends, 0) as extends,
			COALESCE(extend_bytes, 0) as extend_bytes,
			COALESCE(extend_time, 0) as extend_time
		FROM pg_stat_io 
		WHERE reads > 0 OR writes > 0 OR extends > 0
		ORDER BY reads DESC, writes DESC
		LIMIT 20
	`
	
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query pg_stat_io: %w", err)
	}
	defer rows.Close()
	
	var stats []models.IOStats
	for rows.Next() {
		var stat models.IOStats
		stat.Timestamp = time.Now()
		
		err := rows.Scan(
			&stat.BackendType,
			&stat.ObjectName,
			&stat.Context,
			&stat.Reads,
			&stat.ReadBytes,
			&stat.ReadTime,
			&stat.Writes,
			&stat.WriteBytes,
			&stat.WriteTime,
			&stat.Extends,
			&stat.ExtendBytes,
			&stat.ExtendTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pg_stat_io row: %w", err)
		}
		
		stats = append(stats, stat)
	}
	
	return stats, nil
}

// RunIOBenchmark executes an I/O benchmark test
func (s *IOService) RunIOBenchmark(req models.BenchmarkRequest) (*models.BenchmarkResult, error) {
	result := &models.BenchmarkResult{
		TestType:  req.TestType,
		Timestamp: time.Now(),
	}
	
	// Get current I/O method
	status, err := s.GetIOStatus()
	if err != nil {
		return nil, fmt.Errorf("failed to get I/O status: %w", err)
	}
	result.IOMethod = status.IOMethod
	
	// Create test table if needed
	testTable := fmt.Sprintf("io_benchmark_test_%d", time.Now().Unix())
	if req.TableName != "" {
		testTable = req.TableName
	}
	
	// Create test data
	createTableQuery := fmt.Sprintf(`
		CREATE TEMP TABLE %s AS 
		SELECT 
			i as id,
			md5(i::text) as data,
			random() as value,
			now() + (i || ' seconds')::interval as timestamp
		FROM generate_series(1, %d) i
	`, testTable, req.DataSizeMB*1000) // Rough approximation
	
	_, err = s.db.Exec(createTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create test table: %w", err)
	}
	
	// Run the benchmark based on test type
	startTime := time.Now()
	var rowsProcessed int64
	
	switch req.TestType {
	case "sequential_read":
		rowsProcessed, err = s.runSequentialReadTest(testTable, req.Iterations)
	case "random_read":
		rowsProcessed, err = s.runRandomReadTest(testTable, req.Iterations)
	case "bulk_insert":
		rowsProcessed, err = s.runBulkInsertTest(testTable, req.DataSizeMB*1000)
	default:
		return nil, fmt.Errorf("unsupported test type: %s", req.TestType)
	}
	
	if err != nil {
		return nil, fmt.Errorf("benchmark test failed: %w", err)
	}
	
	result.Duration = time.Since(startTime)
	result.RowsProcessed = rowsProcessed
	result.OperationsPerSec = float64(rowsProcessed) / result.Duration.Seconds()
	
	// Get I/O stats after test
	afterStats, err := s.GetIOStats()
	if err == nil && len(afterStats) > 0 {
		result.BytesRead = afterStats[0].ReadBytes
		result.BytesWritten = afterStats[0].WriteBytes
		if result.BytesRead > 0 {
			result.ThroughputMBPerSec = float64(result.BytesRead) / (1024 * 1024) / result.Duration.Seconds()
		}
	}
	
	// Clean up test table
	_, _ = s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", testTable))
	
	return result, nil
}

func (s *IOService) runSequentialReadTest(tableName string, iterations int) (int64, error) {
	var totalRows int64
	
	for i := 0; i < iterations; i++ {
		var count int64
		query := fmt.Sprintf("SELECT COUNT(*) FROM %s", tableName)
		err := s.db.QueryRow(query).Scan(&count)
		if err != nil {
			return totalRows, err
		}
		totalRows += count
	}
	
	return totalRows, nil
}

func (s *IOService) runRandomReadTest(tableName string, iterations int) (int64, error) {
	var totalRows int64
	
	for i := 0; i < iterations; i++ {
		var count int64
		query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id = (random() * (SELECT max(id) FROM %s))::int", tableName, tableName)
		err := s.db.QueryRow(query).Scan(&count)
		if err != nil {
			return totalRows, err
		}
		totalRows += count
	}
	
	return totalRows, nil
}

func (s *IOService) runBulkInsertTest(tableName string, rowCount int) (int64, error) {
	insertTable := tableName + "_insert"
	
	query := fmt.Sprintf(`
		CREATE TEMP TABLE %s AS 
		SELECT 
			i as id,
			md5(i::text) as data,
			random() as value
		FROM generate_series(1, %d) i
	`, insertTable, rowCount)
	
	_, err := s.db.Exec(query)
	if err != nil {
		return 0, err
	}
	
	return int64(rowCount), nil
}

// GetOptimizationRecommendations analyzes current configuration and suggests improvements
func (s *IOService) GetOptimizationRecommendations() ([]models.OptimizationRecommendation, error) {
	var recommendations []models.OptimizationRecommendation
	
	status, err := s.GetIOStatus()
	if err != nil {
		return nil, err
	}
	
	// Check I/O method
	if status.IOMethod != "io_uring" {
		recommendations = append(recommendations, models.OptimizationRecommendation{
			Parameter:        "io_method",
			CurrentValue:     status.IOMethod,
			RecommendedValue: "io_uring",
			Reason:          "io_uring provides better performance on Linux systems",
			Impact:          "20-40% improvement in I/O intensive workloads",
			Priority:        "high",
		})
	}
	
	// Check I/O concurrency
	if status.EffectiveIOConcurrency < 16 {
		recommendations = append(recommendations, models.OptimizationRecommendation{
			Parameter:        "effective_io_concurrency",
			CurrentValue:     fmt.Sprintf("%d", status.EffectiveIOConcurrency),
			RecommendedValue: "16",
			Reason:          "Higher concurrency improves parallel I/O operations",
			Impact:          "10-25% improvement in sequential scans",
			Priority:        "medium",
		})
	}
	
	// Check combine limits
	if status.IOCombineLimit < 32 {
		recommendations = append(recommendations, models.OptimizationRecommendation{
			Parameter:        "io_combine_limit",
			CurrentValue:     fmt.Sprintf("%d", status.IOCombineLimit),
			RecommendedValue: "32",
			Reason:          "Batching I/O operations reduces syscall overhead",
			Impact:          "5-15% improvement in bulk operations",
			Priority:        "low",
		})
	}
	
	return recommendations, nil
}