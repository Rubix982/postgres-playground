package services

import (
	"database/sql"
	"fmt"
	"time"

	"virtual-columns/internal/models"
)

type PerformanceService struct {
	db *sql.DB
}

func NewPerformanceService(db *sql.DB) *PerformanceService {
	return &PerformanceService{db: db}
}

// TestReadPerformance compares read performance between virtual and stored columns
func (s *PerformanceService) TestReadPerformance(req models.PerformanceTestRequest) (*models.ComparisonResult, error) {
	// Set defaults
	if req.Iterations == 0 {
		req.Iterations = 100
	}
	if req.RowCount == 0 {
		req.RowCount = 10000
	}
	
	var virtualResult, storedResult models.PerformanceResult
	var err error
	
	// Test virtual column if specified
	if req.VirtualColumn != "" {
		virtualResult, err = s.testColumnReadPerformance(req.TableName, req.VirtualColumn, "virtual", req.Iterations, req.RowCount)
		if err != nil {
			return nil, fmt.Errorf("virtual column test failed: %w", err)
		}
	}
	
	// Test stored column if specified
	if req.StoredColumn != "" {
		storedResult, err = s.testColumnReadPerformance(req.TableName, req.StoredColumn, "stored", req.Iterations, req.RowCount)
		if err != nil {
			return nil, fmt.Errorf("stored column test failed: %w", err)
		}
	}
	
	// Compare results
	comparison := s.comparePerformanceResults(virtualResult, storedResult, "virtual", "stored")
	
	return &comparison, nil
}

// TestWritePerformance compares write performance impact of virtual vs stored columns
func (s *PerformanceService) TestWritePerformance(req models.WritePerformanceRequest) (*models.ComparisonResult, error) {
	if req.RowCount == 0 {
		req.RowCount = 10000
	}
	if req.BatchSize == 0 {
		req.BatchSize = 1000
	}
	
	var virtualResult, storedResult models.PerformanceResult
	var err error
	
	if req.TestVirtual {
		virtualResult, err = s.testWritePerformanceWithVirtual(req.RowCount, req.BatchSize)
		if err != nil {
			return nil, fmt.Errorf("virtual column write test failed: %w", err)
		}
	}
	
	if req.TestStored {
		storedResult, err = s.testWritePerformanceWithStored(req.RowCount, req.BatchSize)
		if err != nil {
			return nil, fmt.Errorf("stored column write test failed: %w", err)
		}
	}
	
	comparison := s.comparePerformanceResults(virtualResult, storedResult, "virtual", "stored")
	
	return &comparison, nil
}

// CompareStorageRequirements analyzes storage requirements for virtual vs stored columns
func (s *PerformanceService) CompareStorageRequirements(req models.StorageComparisonRequest) (*models.StorageAnalysis, error) {
	// Get table storage information
	tableNames := req.TableNames
	if len(tableNames) == 0 {
		// Get all tables with generated columns
		var err error
		tableNames, err = s.getTablesWithGeneratedColumns(req.SchemaName)
		if err != nil {
			return nil, fmt.Errorf("failed to get tables: %w", err)
		}
	}
	
	analysis := &models.StorageAnalysis{}
	
	for _, tableName := range tableNames {
		tableAnalysis, err := s.analyzeTableStorage(tableName, req.IncludeIndexes)
		if err != nil {
			continue // Skip tables with errors
		}
		
		analysis.TableSizeBytes += tableAnalysis.TableSizeBytes
		analysis.VirtualColumns += tableAnalysis.VirtualColumns
		analysis.StoredColumns += tableAnalysis.StoredColumns
		analysis.EstimatedSavingsBytes += tableAnalysis.EstimatedSavingsBytes
	}
	
	// Calculate overall savings percentage
	if analysis.TableSizeBytes > 0 {
		analysis.SavingsPercent = float64(analysis.EstimatedSavingsBytes) / float64(analysis.TableSizeBytes) * 100
	}
	
	// Determine storage efficiency
	if analysis.VirtualColumns > analysis.StoredColumns {
		analysis.StorageEfficiency = "Optimized (mostly virtual)"
	} else if analysis.StoredColumns > analysis.VirtualColumns {
		analysis.StorageEfficiency = "Consider more virtual columns"
	} else {
		analysis.StorageEfficiency = "Balanced approach"
	}
	
	return analysis, nil
}

// RunComprehensiveBenchmark runs a full performance benchmark
func (s *PerformanceService) RunComprehensiveBenchmark() (*models.BenchmarkSuite, error) {
	suite := &models.BenchmarkSuite{
		StartTime: time.Now(),
		Tests:     make(map[string]models.ComparisonResult),
	}
	
	// Test 1: Read performance on products table
	readTest := models.PerformanceTestRequest{
		TableName:     "products",
		VirtualColumn: "final_price",
		StoredColumn:  "final_price_stored",
		Iterations:    50,
		RowCount:      10000,
	}
	
	readResult, err := s.TestReadPerformance(readTest)
	if err == nil {
		suite.Tests["read_performance"] = *readResult
	}
	
	// Test 2: Write performance comparison
	writeTest := models.WritePerformanceRequest{
		RowCount:    5000,
		TestVirtual: true,
		TestStored:  true,
		BatchSize:   1000,
	}
	
	writeResult, err := s.TestWritePerformance(writeTest)
	if err == nil {
		suite.Tests["write_performance"] = *writeResult
	}
	
	// Test 3: Storage analysis
	storageReq := models.StorageComparisonRequest{
		IncludeIndexes: true,
	}
	
	storageResult, err := s.CompareStorageRequirements(storageReq)
	if err == nil {
		suite.StorageAnalysis = *storageResult
	}
	
	suite.EndTime = time.Now()
	suite.Duration = suite.EndTime.Sub(suite.StartTime)
	
	return suite, nil
}

func (s *PerformanceService) testColumnReadPerformance(tableName, columnName, columnType string, iterations, rowCount int) (models.PerformanceResult, error) {
	result := models.PerformanceResult{
		TestType:    "read",
		ColumnType:  columnType,
		ColumnName:  columnName,
		Timestamp:   time.Now(),
	}
	
	// Prepare query
	query := fmt.Sprintf("SELECT AVG(%s) FROM %s LIMIT %d", columnName, tableName, rowCount)
	
	// Run performance test
	start := time.Now()
	
	for i := 0; i < iterations; i++ {
		var avg sql.NullFloat64
		err := s.db.QueryRow(query).Scan(&avg)
		if err != nil {
			return result, fmt.Errorf("query failed: %w", err)
		}
	}
	
	result.ExecutionTime = time.Since(start)
	result.RowsProcessed = int64(iterations * rowCount)
	result.RowsPerSecond = float64(result.RowsProcessed) / result.ExecutionTime.Seconds()
	
	return result, nil
}

func (s *PerformanceService) testWritePerformanceWithVirtual(rowCount, batchSize int) (models.PerformanceResult, error) {
	result := models.PerformanceResult{
		TestType:   "write",
		ColumnType: "virtual",
		Timestamp:  time.Now(),
	}
	
	// Create test table with virtual columns
	tableName := fmt.Sprintf("perf_test_virtual_%d", time.Now().Unix())
	
	createSQL := fmt.Sprintf(`
		CREATE TEMP TABLE %s (
			id SERIAL PRIMARY KEY,
			base_price DECIMAL(10,2),
			tax_rate DECIMAL(5,4) DEFAULT 0.0825,
			final_price GENERATED ALWAYS AS (base_price * (1 + tax_rate))
		)
	`, tableName)
	
	_, err := s.db.Exec(createSQL)
	if err != nil {
		return result, fmt.Errorf("failed to create test table: %w", err)
	}
	defer s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	
	// Insert data in batches
	start := time.Now()
	
	for batch := 0; batch < rowCount; batch += batchSize {
		currentBatch := batchSize
		if batch+batchSize > rowCount {
			currentBatch = rowCount - batch
		}
		
		insertSQL := fmt.Sprintf(`
			INSERT INTO %s (base_price, tax_rate)
			SELECT 
				random() * 1000 + 10,
				0.05 + random() * 0.10
			FROM generate_series(1, %d)
		`, tableName, currentBatch)
		
		_, err := s.db.Exec(insertSQL)
		if err != nil {
			return result, fmt.Errorf("batch insert failed: %w", err)
		}
	}
	
	result.ExecutionTime = time.Since(start)
	result.RowsProcessed = int64(rowCount)
	result.RowsPerSecond = float64(rowCount) / result.ExecutionTime.Seconds()
	
	return result, nil
}

func (s *PerformanceService) testWritePerformanceWithStored(rowCount, batchSize int) (models.PerformanceResult, error) {
	result := models.PerformanceResult{
		TestType:   "write", 
		ColumnType: "stored",
		Timestamp:  time.Now(),
	}
	
	// Create test table with stored columns
	tableName := fmt.Sprintf("perf_test_stored_%d", time.Now().Unix())
	
	createSQL := fmt.Sprintf(`
		CREATE TEMP TABLE %s (
			id SERIAL PRIMARY KEY,
			base_price DECIMAL(10,2),
			tax_rate DECIMAL(5,4) DEFAULT 0.0825,
			final_price GENERATED ALWAYS AS (base_price * (1 + tax_rate)) STORED
		)
	`, tableName)
	
	_, err := s.db.Exec(createSQL)
	if err != nil {
		return result, fmt.Errorf("failed to create test table: %w", err)
	}
	defer s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	
	// Insert data in batches
	start := time.Now()
	
	for batch := 0; batch < rowCount; batch += batchSize {
		currentBatch := batchSize
		if batch+batchSize > rowCount {
			currentBatch = rowCount - batch
		}
		
		insertSQL := fmt.Sprintf(`
			INSERT INTO %s (base_price, tax_rate)
			SELECT 
				random() * 1000 + 10,
				0.05 + random() * 0.10
			FROM generate_series(1, %d)
		`, tableName, currentBatch)
		
		_, err := s.db.Exec(insertSQL)
		if err != nil {
			return result, fmt.Errorf("batch insert failed: %w", err)
		}
	}
	
	result.ExecutionTime = time.Since(start)
	result.RowsProcessed = int64(rowCount)
	result.RowsPerSecond = float64(rowCount) / result.ExecutionTime.Seconds()
	
	return result, nil
}

func (s *PerformanceService) comparePerformanceResults(result1, result2 models.PerformanceResult, name1, name2 string) models.ComparisonResult {
	comparison := models.ComparisonResult{
		VirtualResult: result1,
		StoredResult:  result2,
	}
	
	if result1.ExecutionTime > 0 && result2.ExecutionTime > 0 {
		ratio1 := result2.ExecutionTime.Seconds() / result1.ExecutionTime.Seconds()
		ratio2 := result1.ExecutionTime.Seconds() / result2.ExecutionTime.Seconds()
		
		if result1.ExecutionTime < result2.ExecutionTime {
			comparison.Winner = name1
			comparison.SpeedRatio = ratio1
			comparison.Recommendation = fmt.Sprintf("%s is %.2fx faster than %s", name1, ratio1, name2)
		} else if result2.ExecutionTime < result1.ExecutionTime {
			comparison.Winner = name2
			comparison.SpeedRatio = ratio2
			comparison.Recommendation = fmt.Sprintf("%s is %.2fx faster than %s", name2, ratio2, name1)
		} else {
			comparison.Winner = "tie"
			comparison.SpeedRatio = 1.0
			comparison.Recommendation = "Both approaches perform similarly"
		}
	}
	
	return comparison
}

func (s *PerformanceService) getTablesWithGeneratedColumns(schemaName string) ([]string, error) {
	query := `
		SELECT DISTINCT c.relname as table_name
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE a.attgenerated IN ('v', 's')
		AND n.nspname = COALESCE($1, 'public')
		ORDER BY c.relname
	`
	
	rows, err := s.db.Query(query, schemaName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var tables []string
	for rows.Next() {
		var tableName string
		if rows.Scan(&tableName) == nil {
			tables = append(tables, tableName)
		}
	}
	
	return tables, nil
}

func (s *PerformanceService) analyzeTableStorage(tableName string, includeIndexes bool) (*models.StorageAnalysis, error) {
	analysis := &models.StorageAnalysis{}
	
	// Get table size
	var tableSize int64
	sizeQuery := "SELECT pg_relation_size($1)"
	if includeIndexes {
		sizeQuery = "SELECT pg_total_relation_size($1)"
	}
	
	err := s.db.QueryRow(sizeQuery, tableName).Scan(&tableSize)
	if err != nil {
		return nil, err
	}
	analysis.TableSizeBytes = tableSize
	
	// Get generated column counts
	columnQuery := `
		SELECT 
			COUNT(CASE WHEN a.attgenerated = 'v' THEN 1 END) as virtual_count,
			COUNT(CASE WHEN a.attgenerated = 's' THEN 1 END) as stored_count
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		WHERE c.relname = $1
		AND a.attgenerated IN ('v', 's')
	`
	
	err = s.db.QueryRow(columnQuery, tableName).Scan(&analysis.VirtualColumns, &analysis.StoredColumns)
	if err != nil {
		return nil, err
	}
	
	// Estimate storage savings (rough calculation)
	// Assume each stored generated column uses ~10% of table size
	if analysis.StoredColumns > 0 {
		estimatedStoredColumnSize := analysis.TableSizeBytes * int64(analysis.StoredColumns) / 10
		analysis.EstimatedSavingsBytes = estimatedStoredColumnSize
	}
	
	return analysis, nil
}

// Additional model for benchmark suite
type BenchmarkSuite struct {
	StartTime       time.Time                          `json:"start_time"`
	EndTime         time.Time                          `json:"end_time"`
	Duration        time.Duration                      `json:"duration_ms"`
	Tests           map[string]models.ComparisonResult `json:"tests"`
	StorageAnalysis models.StorageAnalysis             `json:"storage_analysis"`
}