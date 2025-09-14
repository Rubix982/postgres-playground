package services

import (
	"database/sql"
	"fmt"

	"virtual-columns/internal/models"
)

type StorageService struct {
	db *sql.DB
}

func NewStorageService(db *sql.DB) *StorageService {
	return &StorageService{db: db}
}

// GetStorageUsage analyzes storage usage across all tables with generated columns
func (s *StorageService) GetStorageUsage() (*StorageUsageReport, error) {
	report := &StorageUsageReport{
		Tables: make([]TableStorageInfo, 0),
	}
	
	// Get all tables with generated columns
	query := `
		SELECT DISTINCT
			n.nspname as schema_name,
			c.relname as table_name,
			pg_total_relation_size(c.oid) as total_size,
			pg_relation_size(c.oid) as table_size,
			COUNT(CASE WHEN a.attgenerated = 'v' THEN 1 END) as virtual_columns,
			COUNT(CASE WHEN a.attgenerated = 's' THEN 1 END) as stored_columns,
			COUNT(*) as total_generated_columns
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE a.attgenerated IN ('v', 's')
		AND n.nspname NOT IN ('information_schema', 'pg_catalog')
		GROUP BY n.nspname, c.relname, c.oid
		ORDER BY pg_total_relation_size(c.oid) DESC
	`
	
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query storage usage: %w", err)
	}
	defer rows.Close()
	
	for rows.Next() {
		var table TableStorageInfo
		err := rows.Scan(
			&table.SchemaName,
			&table.TableName,
			&table.TotalSizeBytes,
			&table.TableSizeBytes,
			&table.VirtualColumns,
			&table.StoredColumns,
			&table.TotalGeneratedColumns,
		)
		if err != nil {
			continue
		}
		
		table.IndexSizeBytes = table.TotalSizeBytes - table.TableSizeBytes
		
		// Calculate estimated savings if all stored columns were virtual
		if table.StoredColumns > 0 {
			// Rough estimate: each stored column adds ~5% to table size
			table.EstimatedSavingsBytes = int64(float64(table.TableSizeBytes) * 0.05 * float64(table.StoredColumns))
		}
		
		table.StorageEfficiency = s.calculateStorageEfficiency(table.VirtualColumns, table.StoredColumns)
		
		report.Tables = append(report.Tables, table)
		
		// Update report totals
		report.TotalTables++
		report.TotalSizeBytes += table.TotalSizeBytes
		report.TotalVirtualColumns += table.VirtualColumns
		report.TotalStoredColumns += table.StoredColumns
		report.TotalEstimatedSavings += table.EstimatedSavingsBytes
	}
	
	// Calculate overall efficiency
	if report.TotalSizeBytes > 0 {
		report.SavingsPercentage = float64(report.TotalEstimatedSavings) / float64(report.TotalSizeBytes) * 100
	}
	
	report.OverallEfficiency = s.calculateStorageEfficiency(report.TotalVirtualColumns, report.TotalStoredColumns)
	
	return report, nil
}

// CompareVirtualVsStored provides detailed comparison between virtual and stored columns
func (s *StorageService) CompareVirtualVsStored() (*VirtualVsStoredComparison, error) {
	comparison := &VirtualVsStoredComparison{}
	
	// Get virtual column statistics
	virtualStats, err := s.getColumnTypeStats("v")
	if err != nil {
		return nil, fmt.Errorf("failed to get virtual column stats: %w", err)
	}
	comparison.VirtualStats = virtualStats
	
	// Get stored column statistics  
	storedStats, err := s.getColumnTypeStats("s")
	if err != nil {
		return nil, fmt.Errorf("failed to get stored column stats: %w", err)
	}
	comparison.StoredStats = storedStats
	
	// Calculate comparison metrics
	comparison.StorageSavings = s.calculateStorageSavings(virtualStats, storedStats)
	comparison.PerformanceTradeoffs = s.calculatePerformanceTradeoffs()
	comparison.Recommendations = s.generateRecommendations(virtualStats, storedStats)
	
	return comparison, nil
}

// CalculateStorageSavings calculates potential storage savings
func (s *StorageService) CalculateStorageSavings() (*StorageSavingsAnalysis, error) {
	analysis := &StorageSavingsAnalysis{}
	
	// Get current storage breakdown
	query := `
		SELECT 
			SUM(pg_total_relation_size(c.oid)) as total_size,
			SUM(pg_relation_size(c.oid)) as table_size,
			COUNT(CASE WHEN a.attgenerated = 'v' THEN 1 END) as virtual_columns,
			COUNT(CASE WHEN a.attgenerated = 's' THEN 1 END) as stored_columns
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE a.attgenerated IN ('v', 's')
		AND n.nspname = 'public'
	`
	
	err := s.db.QueryRow(query).Scan(
		&analysis.CurrentTotalSize,
		&analysis.CurrentTableSize, 
		&analysis.CurrentVirtualColumns,
		&analysis.CurrentStoredColumns,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate storage savings: %w", err)
	}
	
	// Estimate potential savings scenarios
	analysis.Scenarios = []SavingsScenario{
		{
			Name:        "Convert all stored to virtual",
			Description: "Maximum storage savings by converting all stored generated columns to virtual",
			StoredToVirtual: analysis.CurrentStoredColumns,
			VirtualToStored: 0,
			EstimatedSavings: int64(float64(analysis.CurrentTableSize) * 0.05 * float64(analysis.CurrentStoredColumns)),
			SavingsPercent: float64(analysis.CurrentStoredColumns) * 5.0, // 5% per stored column
		},
		{
			Name:        "Hybrid approach (80% virtual)",
			Description: "Keep performance-critical columns stored, convert others to virtual",
			StoredToVirtual: int(float64(analysis.CurrentStoredColumns) * 0.8),
			VirtualToStored: 0,
			EstimatedSavings: int64(float64(analysis.CurrentTableSize) * 0.04 * float64(analysis.CurrentStoredColumns)),
			SavingsPercent: float64(analysis.CurrentStoredColumns) * 4.0,
		},
		{
			Name:        "Performance optimized (50% virtual)",
			Description: "Balance between storage savings and read performance",
			StoredToVirtual: analysis.CurrentStoredColumns / 2,
			VirtualToStored: 0,
			EstimatedSavings: int64(float64(analysis.CurrentTableSize) * 0.025 * float64(analysis.CurrentStoredColumns)),
			SavingsPercent: float64(analysis.CurrentStoredColumns) * 2.5,
		},
	}
	
	return analysis, nil
}

func (s *StorageService) getColumnTypeStats(generationType string) (ColumnTypeStats, error) {
	var stats ColumnTypeStats
	
	query := `
		SELECT 
			COUNT(*) as column_count,
			COUNT(DISTINCT c.oid) as table_count,
			SUM(pg_total_relation_size(c.oid)) as total_storage_bytes,
			AVG(pg_total_relation_size(c.oid)) as avg_table_size_bytes
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid  
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE a.attgenerated = $1
		AND n.nspname = 'public'
	`
	
	var totalStorage, avgTableSize sql.NullInt64
	
	err := s.db.QueryRow(query, generationType).Scan(
		&stats.ColumnCount,
		&stats.TableCount,
		&totalStorage,
		&avgTableSize,
	)
	if err != nil {
		return stats, err
	}
	
	if totalStorage.Valid {
		stats.TotalStorageBytes = totalStorage.Int64
	}
	if avgTableSize.Valid {
		stats.AvgTableSizeBytes = avgTableSize.Int64
	}
	
	// Get common data types for this generation type
	datatypeQuery := `
		SELECT t.typname, COUNT(*) as count
		FROM pg_attribute a
		JOIN pg_type t ON t.oid = a.atttypid
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE a.attgenerated = $1
		AND n.nspname = 'public'
		GROUP BY t.typname
		ORDER BY count DESC
		LIMIT 5
	`
	
	rows, err := s.db.Query(datatypeQuery, generationType)
	if err == nil {
		defer rows.Close()
		
		stats.CommonDataTypes = make(map[string]int)
		for rows.Next() {
			var dataType string
			var count int
			if rows.Scan(&dataType, &count) == nil {
				stats.CommonDataTypes[dataType] = count
			}
		}
	}
	
	return stats, nil
}

func (s *StorageService) calculateStorageEfficiency(virtualCols, storedCols int) string {
	total := virtualCols + storedCols
	if total == 0 {
		return "No generated columns"
	}
	
	virtualPercent := float64(virtualCols) / float64(total) * 100
	
	switch {
	case virtualPercent >= 80:
		return "Excellent (mostly virtual)"
	case virtualPercent >= 60:
		return "Good (virtual preferred)"
	case virtualPercent >= 40:
		return "Balanced approach"
	case virtualPercent >= 20:
		return "Stored heavy (consider virtual)"
	default:
		return "Poor (mostly stored)"
	}
}

func (s *StorageService) calculateStorageSavings(virtualStats, storedStats ColumnTypeStats) StorageSavingsCalculation {
	return StorageSavingsCalculation{
		CurrentVirtualStorage: 0, // Virtual columns don't use storage
		CurrentStoredStorage:  storedStats.TotalStorageBytes,
		PotentialSavings:      int64(float64(storedStats.TotalStorageBytes) * 0.1), // Estimate 10% savings
		SavingsPercent:        10.0,
	}
}

func (s *StorageService) calculatePerformanceTradeoffs() PerformanceTradeoffs {
	return PerformanceTradeoffs{
		ReadPerformance: map[string]string{
			"virtual": "Slower (computed on read)",
			"stored":  "Faster (pre-computed)",
		},
		WritePerformance: map[string]string{
			"virtual": "Faster (no computation during write)",
			"stored":  "Slower (computed during write)",
		},
		StorageOverhead: map[string]string{
			"virtual": "None",
			"stored":  "Full column storage required",
		},
		IndexSupport: map[string]string{
			"virtual": "Limited (cannot index virtual columns directly)",
			"stored":  "Full (can be indexed like regular columns)",
		},
	}
}

func (s *StorageService) generateRecommendations(virtualStats, storedStats ColumnTypeStats) []string {
	recommendations := []string{}
	
	totalColumns := virtualStats.ColumnCount + storedStats.ColumnCount
	if totalColumns == 0 {
		return []string{"No generated columns found"}
	}
	
	virtualPercent := float64(virtualStats.ColumnCount) / float64(totalColumns) * 100
	
	if virtualPercent < 50 {
		recommendations = append(recommendations, 
			"Consider converting some stored columns to virtual for storage savings")
	}
	
	if storedStats.ColumnCount > 0 {
		recommendations = append(recommendations,
			"Evaluate if stored columns are frequently accessed to justify storage cost")
	}
	
	if virtualStats.ColumnCount > 0 {
		recommendations = append(recommendations,
			"Monitor virtual column query performance for complex calculations")
	}
	
	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Current configuration appears balanced")
	}
	
	return recommendations
}

// Additional models for storage service

type StorageUsageReport struct {
	TotalTables            int                 `json:"total_tables"`
	TotalSizeBytes         int64               `json:"total_size_bytes"`
	TotalVirtualColumns    int                 `json:"total_virtual_columns"`
	TotalStoredColumns     int                 `json:"total_stored_columns"`
	TotalEstimatedSavings  int64               `json:"total_estimated_savings_bytes"`
	SavingsPercentage      float64             `json:"savings_percentage"`
	OverallEfficiency      string              `json:"overall_efficiency"`
	Tables                 []TableStorageInfo  `json:"tables"`
}

type TableStorageInfo struct {
	SchemaName              string `json:"schema_name"`
	TableName               string `json:"table_name"`
	TotalSizeBytes          int64  `json:"total_size_bytes"`
	TableSizeBytes          int64  `json:"table_size_bytes"`
	IndexSizeBytes          int64  `json:"index_size_bytes"`
	VirtualColumns          int    `json:"virtual_columns"`
	StoredColumns           int    `json:"stored_columns"`
	TotalGeneratedColumns   int    `json:"total_generated_columns"`
	EstimatedSavingsBytes   int64  `json:"estimated_savings_bytes"`
	StorageEfficiency       string `json:"storage_efficiency"`
}

type VirtualVsStoredComparison struct {
	VirtualStats          ColumnTypeStats             `json:"virtual_stats"`
	StoredStats           ColumnTypeStats             `json:"stored_stats"`
	StorageSavings        StorageSavingsCalculation   `json:"storage_savings"`
	PerformanceTradeoffs  PerformanceTradeoffs        `json:"performance_tradeoffs"`
	Recommendations       []string                    `json:"recommendations"`
}

type ColumnTypeStats struct {
	ColumnCount         int            `json:"column_count"`
	TableCount          int            `json:"table_count"`
	TotalStorageBytes   int64          `json:"total_storage_bytes"`
	AvgTableSizeBytes   int64          `json:"avg_table_size_bytes"`
	CommonDataTypes     map[string]int `json:"common_data_types"`
}

type StorageSavingsCalculation struct {
	CurrentVirtualStorage int64   `json:"current_virtual_storage_bytes"`
	CurrentStoredStorage  int64   `json:"current_stored_storage_bytes"`
	PotentialSavings      int64   `json:"potential_savings_bytes"`
	SavingsPercent        float64 `json:"savings_percent"`
}

type PerformanceTradeoffs struct {
	ReadPerformance   map[string]string `json:"read_performance"`
	WritePerformance  map[string]string `json:"write_performance"`
	StorageOverhead   map[string]string `json:"storage_overhead"`
	IndexSupport      map[string]string `json:"index_support"`
}

type StorageSavingsAnalysis struct {
	CurrentTotalSize      int64             `json:"current_total_size_bytes"`
	CurrentTableSize      int64             `json:"current_table_size_bytes"`
	CurrentVirtualColumns int               `json:"current_virtual_columns"`
	CurrentStoredColumns  int               `json:"current_stored_columns"`
	Scenarios            []SavingsScenario  `json:"scenarios"`
}

type SavingsScenario struct {
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	StoredToVirtual  int     `json:"stored_to_virtual"`
	VirtualToStored  int     `json:"virtual_to_stored"`
	EstimatedSavings int64   `json:"estimated_savings_bytes"`
	SavingsPercent   float64 `json:"savings_percent"`
}