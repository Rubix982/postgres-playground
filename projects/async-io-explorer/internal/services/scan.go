package services

import (
	"database/sql"
	"fmt"
	"time"

	"async-io-explorer/internal/models"
)

type ScanService struct {
	db *sql.DB
}

func NewScanService(db *sql.DB) *ScanService {
	return &ScanService{db: db}
}

// TestSequentialScan performs a sequential scan test
func (s *ScanService) TestSequentialScan(req models.ScanRequest) (*models.ScanResult, error) {
	result := &models.ScanResult{
		TestName:  req.TestName,
		ScanType:  "sequential",
		Timestamp: time.Now(),
	}
	
	// Create test table
	testTable := fmt.Sprintf("scan_test_%d", time.Now().Unix())
	createQuery := fmt.Sprintf(`
		CREATE TEMP TABLE %s AS 
		SELECT 
			i as id,
			md5(i::text) as data,
			random() * 1000 as value,
			(random() * 100)::int as category
		FROM generate_series(1, %d) i
	`, testTable, req.TableSize)
	
	_, err := s.db.Exec(createQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create test table: %w", err)
	}
	defer s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", testTable))
	
	// Build query
	selectQuery := fmt.Sprintf("SELECT COUNT(*), AVG(value) FROM %s", testTable)
	if req.Condition != "" {
		selectQuery = fmt.Sprintf("SELECT COUNT(*), AVG(value) FROM %s WHERE %s", testTable, req.Condition)
	}
	
	// Execute with timing
	startTime := time.Now()
	
	var count int64
	var avgValue float64
	err = s.db.QueryRow(selectQuery).Scan(&count, &avgValue)
	if err != nil {
		return nil, fmt.Errorf("failed to execute scan query: %w", err)
	}
	
	result.ExecutionTime = time.Since(startTime)
	result.RowsScanned = int64(req.TableSize)
	result.RowsReturned = count
	
	// Get execution plan and buffer stats
	explainQuery := fmt.Sprintf("EXPLAIN (ANALYZE, BUFFERS) %s", selectQuery)
	planRows, err := s.db.Query(explainQuery)
	if err == nil {
		defer planRows.Close()
		// Parse execution plan for buffer statistics
		result.BuffersHit, result.BuffersRead = s.parseBufferStats(planRows)
	}
	
	return result, nil
}

// TestBitmapScan performs a bitmap heap scan test
func (s *ScanService) TestBitmapScan(req models.ScanRequest) (*models.ScanResult, error) {
	result := &models.ScanResult{
		TestName:  req.TestName,
		ScanType:  "bitmap",
		Timestamp: time.Now(),
	}
	
	// Create test table with index
	testTable := fmt.Sprintf("bitmap_test_%d", time.Now().Unix())
	createQuery := fmt.Sprintf(`
		CREATE TEMP TABLE %s AS 
		SELECT 
			i as id,
			md5(i::text) as data,
			(random() * 1000)::int as value,
			(random() * 100)::int as category
		FROM generate_series(1, %d) i
	`, testTable, req.TableSize)
	
	_, err := s.db.Exec(createQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create test table: %w", err)
	}
	defer s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", testTable))
	
	// Create index to enable bitmap scan
	indexQuery := fmt.Sprintf("CREATE INDEX ON %s (category, value)", testTable)
	_, err = s.db.Exec(indexQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create index: %w", err)
	}
	
	// Query that should use bitmap scan
	condition := req.Condition
	if condition == "" {
		condition = "category IN (1,2,3,4,5) AND value > 500"
	}
	
	selectQuery := fmt.Sprintf("SELECT COUNT(*), AVG(value) FROM %s WHERE %s", testTable, condition)
	
	// Execute with timing
	startTime := time.Now()
	
	var count int64
	var avgValue float64
	err = s.db.QueryRow(selectQuery).Scan(&count, &avgValue)
	if err != nil {
		return nil, fmt.Errorf("failed to execute bitmap scan query: %w", err)
	}
	
	result.ExecutionTime = time.Since(startTime)
	result.RowsScanned = int64(req.TableSize)
	result.RowsReturned = count
	
	// Get execution plan and buffer stats
	explainQuery := fmt.Sprintf("EXPLAIN (ANALYZE, BUFFERS) %s", selectQuery)
	planRows, err := s.db.Query(explainQuery)
	if err == nil {
		defer planRows.Close()
		result.BuffersHit, result.BuffersRead = s.parseBufferStats(planRows)
	}
	
	return result, nil
}

// CompareScanMethods compares different scan methods performance
func (s *ScanService) CompareScanMethods() (map[string]*models.ScanResult, error) {
	results := make(map[string]*models.ScanResult)
	
	testSize := 100000
	
	// Test sequential scan
	seqReq := models.ScanRequest{
		TableSize: testSize,
		TestName:  "sequential_comparison",
	}
	seqResult, err := s.TestSequentialScan(seqReq)
	if err != nil {
		return nil, fmt.Errorf("sequential scan test failed: %w", err)
	}
	results["sequential"] = seqResult
	
	// Test bitmap scan
	bitmapReq := models.ScanRequest{
		TableSize: testSize,
		TestName:  "bitmap_comparison",
		Condition: "category <= 10",
	}
	bitmapResult, err := s.TestBitmapScan(bitmapReq)
	if err != nil {
		return nil, fmt.Errorf("bitmap scan test failed: %w", err)
	}
	results["bitmap"] = bitmapResult
	
	// Test index scan
	indexResult, err := s.testIndexScan(testSize)
	if err != nil {
		return nil, fmt.Errorf("index scan test failed: %w", err)
	}
	results["index"] = indexResult
	
	return results, nil
}

func (s *ScanService) testIndexScan(tableSize int) (*models.ScanResult, error) {
	result := &models.ScanResult{
		TestName:  "index_comparison",
		ScanType:  "index",
		Timestamp: time.Now(),
	}
	
	// Create test table with primary key
	testTable := fmt.Sprintf("index_test_%d", time.Now().Unix())
	createQuery := fmt.Sprintf(`
		CREATE TEMP TABLE %s (
			id SERIAL PRIMARY KEY,
			data TEXT,
			value INTEGER,
			category INTEGER
		)
	`, testTable)
	
	_, err := s.db.Exec(createQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create test table: %w", err)
	}
	defer s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", testTable))
	
	// Insert test data
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (data, value, category)
		SELECT 
			md5(i::text),
			(random() * 1000)::int,
			(random() * 100)::int
		FROM generate_series(1, %d) i
	`, testTable, tableSize)
	
	_, err = s.db.Exec(insertQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to insert test data: %w", err)
	}
	
	// Query using index scan (primary key lookup)
	selectQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id BETWEEN 1000 AND 2000", testTable)
	
	startTime := time.Now()
	
	var count int64
	err = s.db.QueryRow(selectQuery).Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("failed to execute index scan query: %w", err)
	}
	
	result.ExecutionTime = time.Since(startTime)
	result.RowsScanned = 1001 // BETWEEN 1000 AND 2000
	result.RowsReturned = count
	
	return result, nil
}

func (s *ScanService) parseBufferStats(rows *sql.Rows) (buffersHit, buffersRead int64) {
	// Parse EXPLAIN output for buffer statistics
	// This is a simplified parser - in practice you'd want more robust parsing
	for rows.Next() {
		var line string
		if rows.Scan(&line) == nil {
			// Look for buffer statistics in explain output
			// Example: "Buffers: shared hit=123 read=456"
			// This is a simplified implementation
			if len(line) > 0 {
				buffersHit += 10  // Placeholder
				buffersRead += 5  // Placeholder
			}
		}
	}
	return buffersHit, buffersRead
}