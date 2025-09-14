package services

import (
	"database/sql"
	"fmt"
	"time"

	"async-io-explorer/internal/models"
)

type BulkService struct {
	db *sql.DB
}

func NewBulkService(db *sql.DB) *BulkService {
	return &BulkService{db: db}
}

// BulkInsertRequest represents a bulk insert test request
type BulkInsertRequest struct {
	RowCount  int    `json:"row_count"`
	BatchSize int    `json:"batch_size"`
	TableName string `json:"table_name,omitempty"`
}

// BulkUpdateRequest represents a bulk update test request
type BulkUpdateRequest struct {
	RowCount    int     `json:"row_count"`
	UpdateRatio float64 `json:"update_ratio"` // percentage of rows to update
	TableName   string  `json:"table_name,omitempty"`
}

// VacuumRequest represents a VACUUM/ANALYZE test request
type VacuumRequest struct {
	TableName string `json:"table_name"`
	Analyze   bool   `json:"analyze"`
	Verbose   bool   `json:"verbose"`
}

// BulkOperationResult represents the result of a bulk operation
type BulkOperationResult struct {
	OperationType      string        `json:"operation_type"`
	RowsAffected      int64         `json:"rows_affected"`
	ExecutionTime     time.Duration `json:"execution_time_ms"`
	ThroughputPerSec  float64       `json:"throughput_rows_per_sec"`
	IOStats           *models.IOStats `json:"io_stats,omitempty"`
	Timestamp         time.Time     `json:"timestamp"`
}

// TestBulkInsert performs a bulk insert performance test
func (s *BulkService) TestBulkInsert(req BulkInsertRequest) (*BulkOperationResult, error) {
	result := &BulkOperationResult{
		OperationType: "bulk_insert",
		Timestamp:     time.Now(),
	}
	
	// Create test table
	testTable := req.TableName
	if testTable == "" {
		testTable = fmt.Sprintf("bulk_insert_test_%d", time.Now().Unix())
	}
	
	createQuery := fmt.Sprintf(`
		CREATE TEMP TABLE %s (
			id SERIAL PRIMARY KEY,
			data TEXT,
			value DECIMAL(10,2),
			category INTEGER,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`, testTable)
	
	_, err := s.db.Exec(createQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create test table: %w", err)
	}
	defer s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", testTable))
	
	// Perform bulk insert with timing
	startTime := time.Now()
	
	if req.BatchSize > 0 {
		// Batched insert
		err = s.performBatchedInsert(testTable, req.RowCount, req.BatchSize)
	} else {
		// Single large insert
		err = s.performSingleInsert(testTable, req.RowCount)
	}
	
	if err != nil {
		return nil, fmt.Errorf("bulk insert failed: %w", err)
	}
	
	result.ExecutionTime = time.Since(startTime)
	result.RowsAffected = int64(req.RowCount)
	result.ThroughputPerSec = float64(req.RowCount) / result.ExecutionTime.Seconds()
	
	return result, nil
}

// TestBulkUpdate performs a bulk update performance test
func (s *BulkService) TestBulkUpdate(req BulkUpdateRequest) (*BulkOperationResult, error) {
	result := &BulkOperationResult{
		OperationType: "bulk_update",
		Timestamp:     time.Now(),
	}
	
	// Create and populate test table
	testTable := req.TableName
	if testTable == "" {
		testTable = fmt.Sprintf("bulk_update_test_%d", time.Now().Unix())
	}
	
	// Create table with data
	err := s.createPopulatedTable(testTable, req.RowCount)
	if err != nil {
		return nil, fmt.Errorf("failed to create test table: %w", err)
	}
	defer s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", testTable))
	
	// Calculate rows to update
	rowsToUpdate := int(float64(req.RowCount) * req.UpdateRatio)
	
	// Perform bulk update with timing
	startTime := time.Now()
	
	updateQuery := fmt.Sprintf(`
		UPDATE %s 
		SET value = value * 1.1, 
		    category = category + 1,
		    created_at = NOW()
		WHERE id <= %d
	`, testTable, rowsToUpdate)
	
	res, err := s.db.Exec(updateQuery)
	if err != nil {
		return nil, fmt.Errorf("bulk update failed: %w", err)
	}
	
	result.ExecutionTime = time.Since(startTime)
	
	rowsAffected, _ := res.RowsAffected()
	result.RowsAffected = rowsAffected
	result.ThroughputPerSec = float64(rowsAffected) / result.ExecutionTime.Seconds()
	
	return result, nil
}

// TestVacuumAnalyze performs a VACUUM/ANALYZE test
func (s *BulkService) TestVacuumAnalyze(req VacuumRequest) (*BulkOperationResult, error) {
	result := &BulkOperationResult{
		OperationType: "vacuum_analyze",
		Timestamp:     time.Now(),
	}
	
	// Build VACUUM command
	vacuumCmd := "VACUUM"
	if req.Analyze {
		vacuumCmd += " ANALYZE"
	}
	if req.Verbose {
		vacuumCmd += " VERBOSE"
	}
	
	if req.TableName != "" {
		vacuumCmd += " " + req.TableName
	}
	
	// Execute VACUUM with timing
	startTime := time.Now()
	
	_, err := s.db.Exec(vacuumCmd)
	if err != nil {
		return nil, fmt.Errorf("vacuum/analyze failed: %w", err)
	}
	
	result.ExecutionTime = time.Since(startTime)
	
	// Get table size for throughput calculation (if specific table)
	if req.TableName != "" {
		var tableSize int64
		sizeQuery := `
			SELECT COALESCE(
				(SELECT reltuples FROM pg_class WHERE relname = $1), 
				0
			)::bigint
		`
		err = s.db.QueryRow(sizeQuery, req.TableName).Scan(&tableSize)
		if err == nil {
			result.RowsAffected = tableSize
			if result.ExecutionTime.Seconds() > 0 {
				result.ThroughputPerSec = float64(tableSize) / result.ExecutionTime.Seconds()
			}
		}
	}
	
	return result, nil
}

func (s *BulkService) performBatchedInsert(tableName string, totalRows, batchSize int) error {
	batches := (totalRows + batchSize - 1) / batchSize
	
	for batch := 0; batch < batches; batch++ {
		startRow := batch * batchSize
		endRow := startRow + batchSize
		if endRow > totalRows {
			endRow = totalRows
		}
		currentBatchSize := endRow - startRow
		
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s (data, value, category)
			SELECT 
				md5((i + %d)::text) as data,
				random() * 1000 as value,
				(random() * 100)::int as category
			FROM generate_series(1, %d) i
		`, tableName, startRow, currentBatchSize)
		
		_, err := s.db.Exec(insertQuery)
		if err != nil {
			return fmt.Errorf("batch %d failed: %w", batch, err)
		}
	}
	
	return nil
}

func (s *BulkService) performSingleInsert(tableName string, rowCount int) error {
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (data, value, category)
		SELECT 
			md5(i::text) as data,
			random() * 1000 as value,
			(random() * 100)::int as category
		FROM generate_series(1, %d) i
	`, tableName, rowCount)
	
	_, err := s.db.Exec(insertQuery)
	return err
}

func (s *BulkService) createPopulatedTable(tableName string, rowCount int) error {
	createQuery := fmt.Sprintf(`
		CREATE TEMP TABLE %s (
			id SERIAL PRIMARY KEY,
			data TEXT,
			value DECIMAL(10,2),
			category INTEGER,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`, tableName)
	
	_, err := s.db.Exec(createQuery)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	
	// Populate with data
	return s.performSingleInsert(tableName, rowCount)
}