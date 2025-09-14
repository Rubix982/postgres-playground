package services

import (
	"database/sql"
	"fmt"
	"time"

	"virtual-columns/internal/models"
)

type MigrationService struct {
	db *sql.DB
}

func NewMigrationService(db *sql.DB) *MigrationService {
	return &MigrationService{db: db}
}

// ConvertToVirtual converts stored generated columns to virtual
func (s *MigrationService) ConvertToVirtual(req ConvertToVirtualRequest) (*MigrationResult, error) {
	result := &MigrationResult{
		Operation:   "convert_to_virtual",
		TableName:   req.TableName,
		ColumnName:  req.ColumnName,
		StartTime:   time.Now(),
	}
	
	if req.DryRun {
		impact, err := s.analyzeConversionImpact(req.TableName, req.ColumnName, "virtual")
		if err != nil {
			return result, fmt.Errorf("failed to analyze impact: %w", err)
		}
		
		result.DryRun = true
		result.EstimatedImpact = *impact
		result.Success = true
		result.Message = "Dry run completed successfully"
		
		return result, nil
	}
	
	if !req.Confirm {
		return result, fmt.Errorf("conversion requires confirmation (set confirm=true)")
	}
	
	// Perform the actual conversion
	err := s.performConversionToVirtual(req.TableName, req.ColumnName)
	if err != nil {
		result.Success = false
		result.Error = err.Error()
		return result, fmt.Errorf("conversion failed: %w", err)
	}
	
	result.Success = true
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Message = "Successfully converted column to virtual"
	
	return result, nil
}

// ConvertToStored converts virtual generated columns to stored
func (s *MigrationService) ConvertToStored(req ConvertToStoredRequest) (*MigrationResult, error) {
	result := &MigrationResult{
		Operation:   "convert_to_stored",
		TableName:   req.TableName,
		ColumnName:  req.ColumnName,
		StartTime:   time.Now(),
	}
	
	if req.DryRun {
		impact, err := s.analyzeConversionImpact(req.TableName, req.ColumnName, "stored")
		if err != nil {
			return result, fmt.Errorf("failed to analyze impact: %w", err)
		}
		
		result.DryRun = true
		result.EstimatedImpact = *impact
		result.Success = true
		result.Message = "Dry run completed successfully"
		
		return result, nil
	}
	
	if !req.Confirm {
		return result, fmt.Errorf("conversion requires confirmation (set confirm=true)")
	}
	
	// Perform the actual conversion
	err := s.performConversionToStored(req.TableName, req.ColumnName)
	if err != nil {
		result.Success = false
		result.Error = err.Error()
		return result, fmt.Errorf("conversion failed: %w", err)
	}
	
	result.Success = true
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Message = "Successfully converted column to stored"
	
	return result, nil
}

// AnalyzeMigrationImpact analyzes the impact of potential migrations
func (s *MigrationService) AnalyzeMigrationImpact() (*models.MigrationAnalysis, error) {
	analysis := &models.MigrationAnalysis{}
	
	// Get overview of current generated columns
	overview, err := s.getGeneratedColumnsOverview()
	if err != nil {
		return nil, fmt.Errorf("failed to get overview: %w", err)
	}
	
	analysis.CurrentVirtualColumns = overview.TotalVirtual
	analysis.CurrentStoredColumns = overview.TotalStored
	
	// Identify migration candidates
	candidates, err := s.identifyMigrationCandidates()
	if err != nil {
		return nil, fmt.Errorf("failed to identify candidates: %w", err)
	}
	analysis.MigrationCandidates = candidates
	
	// Estimate overall impact
	impact := s.estimateOverallImpact(candidates)
	analysis.EstimatedImpact = impact
	
	// Generate recommendations
	analysis.Recommendations = s.generateMigrationRecommendations(overview, candidates)
	
	return analysis, nil
}

func (s *MigrationService) analyzeConversionImpact(tableName, columnName, targetType string) (*models.ImpactAnalysis, error) {
	impact := &models.ImpactAnalysis{}
	
	// Get column information
	columnInfo, err := s.getColumnGenerationInfo(tableName, columnName)
	if err != nil {
		return nil, err
	}
	
	if columnInfo == nil {
		return nil, fmt.Errorf("column not found or not a generated column")
	}
	
	// Get table statistics for impact calculation
	tableStats, err := s.getTableStatistics(tableName)
	if err != nil {
		return nil, err
	}
	
	currentType := columnInfo.GenerationType
	
	// Estimate performance impact based on conversion direction
	if currentType == "stored" && targetType == "virtual" {
		// Converting stored to virtual
		impact.ReadPerformanceChange = -15.0  // Reads will be ~15% slower
		impact.WritePerformanceChange = 10.0  // Writes will be ~10% faster
		impact.StorageChange = -int64(float64(tableStats.TableSizeBytes) * 0.05) // ~5% storage reduction
		impact.IndexImpact = "Indexes on this column will be dropped"
		impact.ReplicationImpact = "Reduced replication overhead"
	} else if currentType == "virtual" && targetType == "stored" {
		// Converting virtual to stored
		impact.ReadPerformanceChange = 15.0   // Reads will be ~15% faster
		impact.WritePerformanceChange = -10.0 // Writes will be ~10% slower
		impact.StorageChange = int64(float64(tableStats.TableSizeBytes) * 0.05) // ~5% storage increase
		impact.IndexImpact = "Column can now be indexed"
		impact.ReplicationImpact = "Increased replication overhead"
	}
	
	return impact, nil
}

func (s *MigrationService) performConversionToVirtual(tableName, columnName string) error {
	// Get current column information
	columnInfo, err := s.getColumnGenerationInfo(tableName, columnName)
	if err != nil {
		return err
	}
	
	if columnInfo.GenerationType != "stored" {
		return fmt.Errorf("column is not a stored generated column")
	}
	
	// Begin transaction
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	
	// Step 1: Create temporary virtual column
	tempColName := columnName + "_temp_virtual"
	createSQL := fmt.Sprintf(
		"ALTER TABLE %s ADD COLUMN %s GENERATED ALWAYS AS (%s)",
		tableName, tempColName, columnInfo.Expression,
	)
	
	_, err = tx.Exec(createSQL)
	if err != nil {
		return fmt.Errorf("failed to create temporary virtual column: %w", err)
	}
	
	// Step 2: Drop original stored column (and any indexes)
	dropSQL := fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s CASCADE", tableName, columnName)
	_, err = tx.Exec(dropSQL)
	if err != nil {
		return fmt.Errorf("failed to drop stored column: %w", err)
	}
	
	// Step 3: Rename temporary column to original name
	renameSQL := fmt.Sprintf(
		"ALTER TABLE %s RENAME COLUMN %s TO %s",
		tableName, tempColName, columnName,
	)
	_, err = tx.Exec(renameSQL)
	if err != nil {
		return fmt.Errorf("failed to rename column: %w", err)
	}
	
	// Commit transaction
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	return nil
}

func (s *MigrationService) performConversionToStored(tableName, columnName string) error {
	// Get current column information
	columnInfo, err := s.getColumnGenerationInfo(tableName, columnName)
	if err != nil {
		return err
	}
	
	if columnInfo.GenerationType != "virtual" {
		return fmt.Errorf("column is not a virtual generated column")
	}
	
	// Begin transaction
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	
	// Step 1: Create temporary stored column
	tempColName := columnName + "_temp_stored"
	createSQL := fmt.Sprintf(
		"ALTER TABLE %s ADD COLUMN %s GENERATED ALWAYS AS (%s) STORED",
		tableName, tempColName, columnInfo.Expression,
	)
	
	_, err = tx.Exec(createSQL)
	if err != nil {
		return fmt.Errorf("failed to create temporary stored column: %w", err)
	}
	
	// Step 2: Drop original virtual column
	dropSQL := fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", tableName, columnName)
	_, err = tx.Exec(dropSQL)
	if err != nil {
		return fmt.Errorf("failed to drop virtual column: %w", err)
	}
	
	// Step 3: Rename temporary column to original name
	renameSQL := fmt.Sprintf(
		"ALTER TABLE %s RENAME COLUMN %s TO %s",
		tableName, tempColName, columnName,
	)
	_, err = tx.Exec(renameSQL)
	if err != nil {
		return fmt.Errorf("failed to rename column: %w", err)
	}
	
	// Commit transaction
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	return nil
}

func (s *MigrationService) getGeneratedColumnsOverview() (*GeneratedColumnsOverview, error) {
	overview := &GeneratedColumnsOverview{}
	
	query := `
		SELECT 
			COUNT(CASE WHEN a.attgenerated = 'v' THEN 1 END) as virtual_count,
			COUNT(CASE WHEN a.attgenerated = 's' THEN 1 END) as stored_count,
			COUNT(DISTINCT c.oid) as table_count
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE a.attgenerated IN ('v', 's')
		AND n.nspname = 'public'
	`
	
	err := s.db.QueryRow(query).Scan(
		&overview.TotalVirtual,
		&overview.TotalStored,
		&overview.TotalTables,
	)
	
	return overview, err
}

func (s *MigrationService) identifyMigrationCandidates() ([]models.ColumnInfo, error) {
	// Find stored columns that could benefit from being virtual
	query := `
		SELECT 
			n.nspname as schema_name,
			c.relname as table_name,
			a.attname as column_name,
			t.typname as data_type,
			CASE a.attgenerated 
				WHEN 'v' THEN 'virtual'
				WHEN 's' THEN 'stored'
			END as generation_type,
			pg_get_expr(a.attgenerated, a.attrelid) as expression
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_type t ON t.oid = a.atttypid
		WHERE a.attgenerated = 's'  -- Focus on stored columns that could be virtual
		AND n.nspname = 'public'
		AND LENGTH(pg_get_expr(a.attgenerated, a.attrelid)) < 200  -- Simple expressions
		ORDER BY n.nspname, c.relname, a.attname
	`
	
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var candidates []models.ColumnInfo
	for rows.Next() {
		var col models.ColumnInfo
		var expression sql.NullString
		
		err := rows.Scan(
			&col.SchemaName,
			&col.TableName,
			&col.ColumnName,
			&col.DataType,
			&col.GenerationType,
			&expression,
		)
		if err != nil {
			continue
		}
		
		if expression.Valid {
			col.Expression = expression.String
		}
		
		candidates = append(candidates, col)
	}
	
	return candidates, nil
}

func (s *MigrationService) estimateOverallImpact(candidates []models.ColumnInfo) models.ImpactAnalysis {
	// Aggregate impact estimation for all candidates
	impact := models.ImpactAnalysis{
		ReadPerformanceChange:  -10.0, // Average read performance impact
		WritePerformanceChange: 8.0,   // Average write performance improvement
		StorageChange:          0,     // Will be calculated based on candidates
		IndexImpact:           fmt.Sprintf("%d stored columns would lose index capability", len(candidates)),
		ReplicationImpact:     "Reduced overall replication overhead",
	}
	
	// Estimate storage savings (rough calculation)
	if len(candidates) > 0 {
		// Assume each stored column saves ~3% of total database size
		impact.StorageChange = int64(len(candidates)) * -1024 * 1024 * 10 // -10MB per column (example)
	}
	
	return impact
}

func (s *MigrationService) generateMigrationRecommendations(overview *GeneratedColumnsOverview, candidates []models.ColumnInfo) []string {
	recommendations := []string{}
	
	total := overview.TotalVirtual + overview.TotalStored
	if total == 0 {
		return []string{"No generated columns found"}
	}
	
	virtualPercent := float64(overview.TotalVirtual) / float64(total) * 100
	
	if virtualPercent < 60 && len(candidates) > 0 {
		recommendations = append(recommendations,
			fmt.Sprintf("Consider converting %d stored columns to virtual for storage savings", len(candidates)))
	}
	
	if overview.TotalStored > 10 {
		recommendations = append(recommendations,
			"Review frequently accessed stored columns to ensure they justify the storage cost")
	}
	
	if len(candidates) > 5 {
		recommendations = append(recommendations,
			"Perform migration in batches to minimize impact on production systems")
	}
	
	recommendations = append(recommendations,
		"Test performance impact in staging environment before production migration")
	
	recommendations = append(recommendations,
		"Consider indexing requirements when converting between virtual and stored columns")
	
	return recommendations
}

func (s *MigrationService) getColumnGenerationInfo(tableName, columnName string) (*ColumnGenerationInfo, error) {
	info := &ColumnGenerationInfo{}
	
	query := `
		SELECT 
			CASE a.attgenerated 
				WHEN 'v' THEN 'virtual'
				WHEN 's' THEN 'stored'
				ELSE 'none'
			END as generation_type,
			COALESCE(pg_get_expr(a.attgenerated, a.attrelid), '') as expression
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		WHERE c.relname = $1 AND a.attname = $2
		AND a.attnum > 0 AND NOT a.attisdropped
	`
	
	err := s.db.QueryRow(query, tableName, columnName).Scan(
		&info.GenerationType,
		&info.Expression,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	
	return info, err
}

func (s *MigrationService) getTableStatistics(tableName string) (*TableStatistics, error) {
	stats := &TableStatistics{}
	
	query := `
		SELECT 
			pg_total_relation_size($1) as total_size,
			pg_relation_size($1) as table_size,
			COALESCE((SELECT reltuples FROM pg_class WHERE relname = $1), 0) as row_count
	`
	
	err := s.db.QueryRow(query, tableName).Scan(
		&stats.TotalSizeBytes,
		&stats.TableSizeBytes,
		&stats.RowCount,
	)
	
	return stats, err
}

// Additional models for migration service

type ConvertToVirtualRequest struct {
	TableName  string `json:"table_name" binding:"required"`
	ColumnName string `json:"column_name" binding:"required"`
	DryRun     bool   `json:"dry_run,omitempty"`
	Confirm    bool   `json:"confirm,omitempty"`
}

type ConvertToStoredRequest struct {
	TableName  string `json:"table_name" binding:"required"`
	ColumnName string `json:"column_name" binding:"required"`
	DryRun     bool   `json:"dry_run,omitempty"`
	Confirm    bool   `json:"confirm,omitempty"`
}

type MigrationResult struct {
	Operation        string                 `json:"operation"`
	TableName        string                 `json:"table_name"`
	ColumnName       string                 `json:"column_name"`
	Success          bool                   `json:"success"`
	DryRun           bool                   `json:"dry_run,omitempty"`
	StartTime        time.Time              `json:"start_time"`
	EndTime          time.Time              `json:"end_time,omitempty"`
	Duration         time.Duration          `json:"duration_ms,omitempty"`
	EstimatedImpact  models.ImpactAnalysis  `json:"estimated_impact,omitempty"`
	Message          string                 `json:"message,omitempty"`
	Error            string                 `json:"error,omitempty"`
}

type GeneratedColumnsOverview struct {
	TotalVirtual int `json:"total_virtual"`
	TotalStored  int `json:"total_stored"`
	TotalTables  int `json:"total_tables"`
}

type ColumnGenerationInfo struct {
	GenerationType string `json:"generation_type"`
	Expression     string `json:"expression"`
}

type TableStatistics struct {
	TotalSizeBytes int64   `json:"total_size_bytes"`
	TableSizeBytes int64   `json:"table_size_bytes"`
	RowCount       float64 `json:"row_count"`
}