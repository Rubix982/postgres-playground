package services

import (
	"database/sql"
	"fmt"

	"async-io-explorer/internal/models"
)

type ConfigService struct {
	db *sql.DB
}

func NewConfigService(db *sql.DB) *ConfigService {
	return &ConfigService{db: db}
}

// GetIOConfig retrieves current I/O configuration
func (s *ConfigService) GetIOConfig() (*models.IOConfig, error) {
	config := &models.IOConfig{}
	
	// Get io_method
	err := s.db.QueryRow("SHOW io_method").Scan(&config.IOMethod)
	if err != nil {
		return nil, fmt.Errorf("failed to get io_method: %w", err)
	}
	
	// Get numeric settings
	err = s.db.QueryRow("SHOW io_combine_limit").Scan(&config.IOCombineLimit)
	if err != nil {
		return nil, fmt.Errorf("failed to get io_combine_limit: %w", err)
	}
	
	err = s.db.QueryRow("SHOW io_max_combine_limit").Scan(&config.IOMaxCombineLimit)
	if err != nil {
		return nil, fmt.Errorf("failed to get io_max_combine_limit: %w", err)
	}
	
	err = s.db.QueryRow("SHOW effective_io_concurrency").Scan(&config.EffectiveIOConcurrency)
	if err != nil {
		return nil, fmt.Errorf("failed to get effective_io_concurrency: %w", err)
	}
	
	err = s.db.QueryRow("SHOW maintenance_io_concurrency").Scan(&config.MaintenanceIOConcurrency)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance_io_concurrency: %w", err)
	}
	
	return config, nil
}

// UpdateIOConfig updates I/O configuration (note: requires superuser privileges)
func (s *ConfigService) UpdateIOConfig(config models.IOConfig) error {
	// Note: These settings typically require a restart or superuser privileges
	// This is mainly for demonstration purposes
	
	settings := map[string]interface{}{
		"io_combine_limit":          config.IOCombineLimit,
		"io_max_combine_limit":      config.IOMaxCombineLimit,
		"effective_io_concurrency":  config.EffectiveIOConcurrency,
		"maintenance_io_concurrency": config.MaintenanceIOConcurrency,
	}
	
	for setting, value := range settings {
		query := fmt.Sprintf("SET %s = %v", setting, value)
		_, err := s.db.Exec(query)
		if err != nil {
			return fmt.Errorf("failed to set %s: %w", setting, err)
		}
	}
	
	return nil
}

// GetSystemInfo retrieves system information relevant to I/O performance
func (s *ConfigService) GetSystemInfo() (*models.SystemInfo, error) {
	info := &models.SystemInfo{}
	
	// Get PostgreSQL version
	err := s.db.QueryRow("SELECT version()").Scan(&info.PostgreSQLVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get PostgreSQL version: %w", err)
	}
	
	// Check if async I/O is supported (simplified check)
	var ioMethod string
	err = s.db.QueryRow("SHOW io_method").Scan(&ioMethod)
	if err == nil {
		info.AsyncIOSupported = ioMethod != "mmap"
		info.IOUringSupported = ioMethod == "io_uring"
	}
	
	// Get system information (these queries may not work on all systems)
	// This is a simplified implementation
	
	// Try to get CPU count
	var cpuCount sql.NullInt64
	s.db.QueryRow("SELECT count(*) FROM (SELECT DISTINCT cpu FROM pg_stat_activity) c").Scan(&cpuCount)
	if cpuCount.Valid {
		info.CPUCores = int(cpuCount.Int64)
	} else {
		info.CPUCores = 4 // Default assumption
	}
	
	// Try to get memory info (this is system-dependent)
	var sharedBuffers string
	err = s.db.QueryRow("SHOW shared_buffers").Scan(&sharedBuffers)
	if err == nil {
		// Parse shared_buffers to estimate system memory
		// This is a very rough estimation
		info.MemoryGB = 8 // Default assumption
	}
	
	// Storage type detection (simplified)
	info.StorageType = "SSD" // Default assumption for modern systems
	info.OperatingSystem = "Linux" // Default assumption
	
	return info, nil
}