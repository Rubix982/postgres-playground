package services

import (
	"database/sql"
	"fmt"
	"strings"

	"virtual-columns/internal/models"
)

type ColumnService struct {
	db *sql.DB
}

func NewColumnService(db *sql.DB) *ColumnService {
	return &ColumnService{db: db}
}

// ListVirtualColumns returns all virtual generated columns
func (s *ColumnService) ListVirtualColumns() ([]models.ColumnInfo, error) {
	query := `
		SELECT 
			n.nspname as schema_name,
			c.relname as table_name,
			a.attname as column_name,
			t.typname as data_type,
			'virtual' as generation_type,
			pg_get_expr(a.attgenerated, a.attrelid) as expression,
			NOT a.attnotnull as is_nullable
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_type t ON t.oid = a.atttypid
		WHERE a.attgenerated = 'v'
		AND n.nspname NOT IN ('information_schema', 'pg_catalog')
		ORDER BY n.nspname, c.relname, a.attname
	`
	
	return s.executeColumnQuery(query)
}

// ListStoredColumns returns all stored generated columns
func (s *ColumnService) ListStoredColumns() ([]models.ColumnInfo, error) {
	query := `
		SELECT 
			n.nspname as schema_name,
			c.relname as table_name,
			a.attname as column_name,
			t.typname as data_type,
			'stored' as generation_type,
			pg_get_expr(a.attgenerated, a.attrelid) as expression,
			NOT a.attnotnull as is_nullable
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_type t ON t.oid = a.atttypid
		WHERE a.attgenerated = 's'
		AND n.nspname NOT IN ('information_schema', 'pg_catalog')
		ORDER BY n.nspname, c.relname, a.attname
	`
	
	return s.executeColumnQuery(query)
}

func (s *ColumnService) executeColumnQuery(query string) ([]models.ColumnInfo, error) {
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query columns: %w", err)
	}
	defer rows.Close()
	
	var columns []models.ColumnInfo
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
			&col.IsNullable,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan column row: %w", err)
		}
		
		if expression.Valid {
			col.Expression = expression.String
		}
		
		columns = append(columns, col)
	}
	
	return columns, nil
}

// CreateColumn creates a new table with virtual and/or stored columns
func (s *ColumnService) CreateColumn(req models.CreateColumnRequest) error {
	// Build CREATE TABLE statement
	var parts []string
	
	// Add base columns
	for _, col := range req.BaseColumns {
		colDef := fmt.Sprintf("%s %s", col.Name, col.DataType)
		if col.NotNull {
			colDef += " NOT NULL"
		}
		if col.Default != "" {
			colDef += " DEFAULT " + col.Default
		}
		parts = append(parts, colDef)
	}
	
	// Add generated columns
	for _, col := range req.GeneratedColumns {
		colType := strings.ToUpper(col.Type)
		if colType == "" {
			colType = "VIRTUAL" // PostgreSQL 18 default
		}
		
		var colDef string
		if colType == "VIRTUAL" {
			// In PostgreSQL 18, virtual is default - no need to specify
			colDef = fmt.Sprintf("%s GENERATED ALWAYS AS (%s)", col.Name, col.Expression)
		} else {
			colDef = fmt.Sprintf("%s GENERATED ALWAYS AS (%s) STORED", col.Name, col.Expression)
		}
		
		parts = append(parts, colDef)
	}
	
	if len(parts) == 0 {
		return fmt.Errorf("no columns specified")
	}
	
	createSQL := fmt.Sprintf("CREATE TABLE %s (%s)", req.TableName, strings.Join(parts, ", "))
	
	_, err := s.db.Exec(createSQL)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	
	return nil
}

// ConvertColumn converts between virtual and stored generated columns
func (s *ColumnService) ConvertColumn(req models.ConvertColumnRequest) (*models.ConvertColumnResult, error) {
	result := &models.ConvertColumnResult{
		TableName:  req.TableName,
		ColumnName: req.ColumnName,
		FromType:   "",
		ToType:     req.TargetType,
		Success:    false,
	}
	
	// Get current column information
	currentInfo, err := s.getColumnInfo(req.TableName, req.ColumnName)
	if err != nil {
		return result, fmt.Errorf("failed to get column info: %w", err)
	}
	
	if currentInfo == nil {
		return result, fmt.Errorf("column %s.%s not found", req.TableName, req.ColumnName)
	}
	
	result.FromType = currentInfo.GenerationType
	
	if currentInfo.GenerationType == strings.ToLower(req.TargetType) {
		return result, fmt.Errorf("column is already %s", req.TargetType)
	}
	
	if currentInfo.Expression == "" {
		return result, fmt.Errorf("column is not a generated column")
	}
	
	if req.DryRun {
		result.DryRun = true
		result.EstimatedImpact = "Conversion would change storage and performance characteristics"
		return result, nil
	}
	
	if !req.Confirm {
		return result, fmt.Errorf("conversion requires confirmation (set confirm=true)")
	}
	
	// Perform the conversion
	err = s.performColumnConversion(req, currentInfo)
	if err != nil {
		return result, fmt.Errorf("conversion failed: %w", err)
	}
	
	result.Success = true
	result.Message = fmt.Sprintf("Successfully converted column from %s to %s", result.FromType, result.ToType)
	
	return result, nil
}

func (s *ColumnService) getColumnInfo(tableName, columnName string) (*models.ColumnInfo, error) {
	query := `
		SELECT 
			n.nspname as schema_name,
			c.relname as table_name,
			a.attname as column_name,
			t.typname as data_type,
			CASE 
				WHEN a.attgenerated = 'v' THEN 'virtual'
				WHEN a.attgenerated = 's' THEN 'stored'
				ELSE 'none'
			END as generation_type,
			COALESCE(pg_get_expr(a.attgenerated, a.attrelid), '') as expression,
			NOT a.attnotnull as is_nullable
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_type t ON t.oid = a.atttypid
		WHERE c.relname = $1 AND a.attname = $2
		AND n.nspname = 'public'
		AND a.attnum > 0
		AND NOT a.attisdropped
	`
	
	var col models.ColumnInfo
	var expression sql.NullString
	
	err := s.db.QueryRow(query, tableName, columnName).Scan(
		&col.SchemaName,
		&col.TableName,
		&col.ColumnName,
		&col.DataType,
		&col.GenerationType,
		&expression,
		&col.IsNullable,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	
	if expression.Valid {
		col.Expression = expression.String
	}
	
	return &col, nil
}

func (s *ColumnService) performColumnConversion(req models.ConvertColumnRequest, currentInfo *models.ColumnInfo) error {
	// This is a complex operation that requires:
	// 1. Creating a new column with the target type
	// 2. Copying data (if converting from virtual to stored)
	// 3. Dropping the old column
	// 4. Renaming the new column
	
	tempColumnName := req.ColumnName + "_temp_conversion"
	
	// Step 1: Create new column with target type
	var createSQL string
	if strings.ToUpper(req.TargetType) == "VIRTUAL" {
		createSQL = fmt.Sprintf(
			"ALTER TABLE %s ADD COLUMN %s GENERATED ALWAYS AS (%s)",
			req.TableName, tempColumnName, currentInfo.Expression,
		)
	} else {
		createSQL = fmt.Sprintf(
			"ALTER TABLE %s ADD COLUMN %s GENERATED ALWAYS AS (%s) STORED",
			req.TableName, tempColumnName, currentInfo.Expression,
		)
	}
	
	_, err := s.db.Exec(createSQL)
	if err != nil {
		return fmt.Errorf("failed to create new column: %w", err)
	}
	
	// Step 2: Drop old column
	dropSQL := fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", req.TableName, req.ColumnName)
	_, err = s.db.Exec(dropSQL)
	if err != nil {
		// Rollback: drop the temp column
		s.db.Exec(fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", req.TableName, tempColumnName))
		return fmt.Errorf("failed to drop old column: %w", err)
	}
	
	// Step 3: Rename new column
	renameSQL := fmt.Sprintf(
		"ALTER TABLE %s RENAME COLUMN %s TO %s",
		req.TableName, tempColumnName, req.ColumnName,
	)
	_, err = s.db.Exec(renameSQL)
	if err != nil {
		return fmt.Errorf("failed to rename new column: %w", err)
	}
	
	return nil
}

// Additional model for conversion result
type ConvertColumnResult struct {
	TableName       string `json:"table_name"`
	ColumnName      string `json:"column_name"`
	FromType        string `json:"from_type"`
	ToType          string `json:"to_type"`
	Success         bool   `json:"success"`
	DryRun          bool   `json:"dry_run,omitempty"`
	EstimatedImpact string `json:"estimated_impact,omitempty"`
	Message         string `json:"message,omitempty"`
}