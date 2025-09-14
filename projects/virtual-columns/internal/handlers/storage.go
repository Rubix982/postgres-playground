package handlers

import (
	"net/http"

	"virtual-columns/internal/services"

	"github.com/gin-gonic/gin"
)

type StorageHandler struct {
	service *services.StorageService
}

func NewStorageHandler(service *services.StorageService) *StorageHandler {
	return &StorageHandler{service: service}
}

// GetStorageUsage analyzes storage usage across all tables with generated columns
func (h *StorageHandler) GetStorageUsage(c *gin.Context) {
	report, err := h.service.GetStorageUsage()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to analyze storage usage",
			"details": err.Error(),
		})
		return
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"storage_report": report,
			"summary": gin.H{
				"total_tables": report.TotalTables,
				"total_size_bytes": report.TotalSizeBytes,
				"virtual_columns": report.TotalVirtualColumns,
				"stored_columns": report.TotalStoredColumns,
				"potential_savings_bytes": report.TotalEstimatedSavings,
				"savings_percentage": report.SavingsPercentage,
				"efficiency_rating": report.OverallEfficiency,
			},
			"postgresql_18_advantages": gin.H{
				"virtual_default": "Virtual columns are now the default in PostgreSQL 18",
				"zero_storage_cost": "Virtual columns require no additional storage space",
				"automatic_optimization": "New default behavior provides automatic storage optimization",
			},
		},
		"message": "Storage usage analysis completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// CompareVirtualVsStored provides detailed comparison between virtual and stored columns
func (h *StorageHandler) CompareVirtualVsStored(c *gin.Context) {
	comparison, err := h.service.CompareVirtualVsStored()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to compare column types",
			"details": err.Error(),
		})
		return
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"comparison": comparison,
			"key_insights": gin.H{
				"storage_efficiency": "Virtual columns provide superior storage efficiency",
				"performance_considerations": gin.H{
					"read_performance": "Stored: faster reads, Virtual: computed on demand",
					"write_performance": "Virtual: faster writes, Stored: computation overhead",
					"indexing": "Stored: full index support, Virtual: limited indexing",
				},
				"postgresql_18_benefits": gin.H{
					"default_behavior": "Virtual is now the default, reducing storage footprint automatically",
					"migration_friendly": "Easy conversion between virtual and stored as needed",
				},
			},
		},
		"message": "Virtual vs stored comparison completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// CalculateStorageSavings calculates potential storage savings scenarios
func (h *StorageHandler) CalculateStorageSavings(c *gin.Context) {
	analysis, err := h.service.CalculateStorageSavings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to calculate storage savings",
			"details": err.Error(),
		})
		return
	}
	
	// Find the best scenario
	bestScenario := analysis.Scenarios[0]
	for _, scenario := range analysis.Scenarios {
		if scenario.EstimatedSavings > bestScenario.EstimatedSavings {
			bestScenario = scenario
		}
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"savings_analysis": analysis,
			"current_state": gin.H{
				"total_size_bytes": analysis.CurrentTotalSize,
				"table_size_bytes": analysis.CurrentTableSize,
				"virtual_columns": analysis.CurrentVirtualColumns,
				"stored_columns": analysis.CurrentStoredColumns,
			},
			"recommended_scenario": bestScenario,
			"postgresql_18_context": gin.H{
				"virtual_default": "PostgreSQL 18 makes virtual columns the default choice",
				"automatic_savings": "New installations automatically benefit from storage optimization",
				"migration_path": "Existing stored columns can be converted to virtual for immediate savings",
			},
		},
		"message": "Storage savings analysis completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// GetTableStorageBreakdown provides detailed storage breakdown for specific tables
func (h *StorageHandler) GetTableStorageBreakdown(c *gin.Context) {
	tableName := c.Param("table")
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Table name is required",
		})
		return
	}
	
	// Get the storage report and find the specific table
	report, err := h.service.GetStorageUsage()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get storage breakdown",
			"details": err.Error(),
		})
		return
	}
	
	var tableInfo *services.TableStorageInfo
	for i, table := range report.Tables {
		if table.TableName == tableName {
			tableInfo = &report.Tables[i]
			break
		}
	}
	
	if tableInfo == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Table not found or has no generated columns",
			"table": tableName,
		})
		return
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"table_name": tableName,
			"storage_breakdown": tableInfo,
			"analysis": gin.H{
				"total_generated_columns": tableInfo.TotalGeneratedColumns,
				"virtual_percentage": float64(tableInfo.VirtualColumns) / float64(tableInfo.TotalGeneratedColumns) * 100,
				"stored_percentage": float64(tableInfo.StoredColumns) / float64(tableInfo.TotalGeneratedColumns) * 100,
				"efficiency_assessment": tableInfo.StorageEfficiency,
			},
			"optimization_potential": gin.H{
				"estimated_savings_bytes": tableInfo.EstimatedSavingsBytes,
				"current_storage_utilization": "Analysis based on PostgreSQL 18 virtual column advantages",
			},
		},
		"message": "Table storage breakdown completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}