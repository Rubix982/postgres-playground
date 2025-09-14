package handlers

import (
	"net/http"

	"virtual-columns/internal/models"
	"virtual-columns/internal/services"

	"github.com/gin-gonic/gin"
)

type PerformanceHandler struct {
	service *services.PerformanceService
}

func NewPerformanceHandler(service *services.PerformanceService) *PerformanceHandler {
	return &PerformanceHandler{service: service}
}

// TestReadPerformance compares read performance between virtual and stored columns
func (h *PerformanceHandler) TestReadPerformance(c *gin.Context) {
	var req models.PerformanceTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Validate that at least one column type is specified
	if req.VirtualColumn == "" && req.StoredColumn == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Must specify either virtual_column or stored_column (or both)",
		})
		return
	}
	
	result, err := h.service.TestReadPerformance(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Read performance test failed",
			"details": err.Error(),
		})
		return
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"test_results": result,
			"test_parameters": gin.H{
				"table_name": req.TableName,
				"virtual_column": req.VirtualColumn,
				"stored_column": req.StoredColumn,
				"iterations": req.Iterations,
				"row_count": req.RowCount,
			},
			"postgresql_18_notes": gin.H{
				"virtual_default": "Virtual columns are now the default in PostgreSQL 18",
				"performance_trade_off": "Virtual: No storage cost, computed on read. Stored: Storage cost, faster reads",
			},
		},
		"message": "Read performance test completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// TestWritePerformance compares write performance impact of virtual vs stored columns
func (h *PerformanceHandler) TestWritePerformance(c *gin.Context) {
	var req models.WritePerformanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Validate that at least one test type is specified
	if !req.TestVirtual && !req.TestStored {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Must specify test_virtual=true or test_stored=true (or both)",
		})
		return
	}
	
	result, err := h.service.TestWritePerformance(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Write performance test failed",
			"details": err.Error(),
		})
		return
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"test_results": result,
			"test_parameters": req,
			"insights": gin.H{
				"virtual_advantage": "Virtual columns have faster writes (no computation during INSERT/UPDATE)",
				"stored_advantage": "Stored columns have faster reads (pre-computed values)",
				"postgresql_18_default": "Virtual is now the default, reducing write overhead",
			},
		},
		"message": "Write performance test completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// CompareStorageRequirements analyzes storage requirements for virtual vs stored columns
func (h *PerformanceHandler) CompareStorageRequirements(c *gin.Context) {
	var req models.StorageComparisonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Use default parameters if JSON binding fails
		req = models.StorageComparisonRequest{
			IncludeIndexes: true,
		}
	}
	
	result, err := h.service.CompareStorageRequirements(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Storage comparison failed",
			"details": err.Error(),
		})
		return
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"storage_analysis": result,
			"comparison_summary": gin.H{
				"total_virtual_columns": result.VirtualColumns,
				"total_stored_columns": result.StoredColumns,
				"storage_savings_bytes": result.EstimatedSavingsBytes,
				"storage_savings_percent": result.SavingsPercent,
				"efficiency_rating": result.StorageEfficiency,
			},
			"postgresql_18_benefits": gin.H{
				"virtual_default": "Virtual columns are now default, providing automatic storage optimization",
				"zero_storage_cost": "Virtual columns use zero additional storage space",
				"dynamic_computation": "Values computed on-demand during queries",
			},
		},
		"message": "Storage requirements analysis completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// RunComprehensiveBenchmark runs a full performance benchmark
func (h *PerformanceHandler) RunComprehensiveBenchmark(c *gin.Context) {
	result, err := h.service.RunComprehensiveBenchmark()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Comprehensive benchmark failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate summary statistics
	summary := h.calculateBenchmarkSummary(result)
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"benchmark_results": result,
			"summary": summary,
			"postgresql_18_insights": gin.H{
				"virtual_columns_default": "PostgreSQL 18 makes virtual columns the default behavior",
				"performance_characteristics": map[string]string{
					"read_performance": "Stored columns: faster reads, Virtual columns: computed on demand",
					"write_performance": "Virtual columns: faster writes, Stored columns: computation overhead",
					"storage_usage": "Virtual columns: zero overhead, Stored columns: full storage required",
					"index_support": "Virtual columns: limited indexing, Stored columns: full index support",
				},
				"migration_recommendation": "Consider virtual columns as default unless frequent reads require stored performance",
			},
		},
		"message": "Comprehensive benchmark completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

func (h *PerformanceHandler) calculateBenchmarkSummary(result *services.BenchmarkSuite) gin.H {
	summary := gin.H{
		"total_tests": len(result.Tests),
		"duration_seconds": result.Duration.Seconds(),
		"test_results": make(map[string]gin.H),
	}
	
	// Summarize individual test results
	for testName, testResult := range result.Tests {
		testSummary := gin.H{
			"winner": testResult.Winner,
			"speed_ratio": testResult.SpeedRatio,
			"recommendation": testResult.Recommendation,
		}
		
		// Add performance metrics if available
		if testResult.VirtualResult.RowsPerSecond > 0 {
			testSummary["virtual_performance"] = gin.H{
				"rows_per_second": testResult.VirtualResult.RowsPerSecond,
				"execution_time_ms": testResult.VirtualResult.ExecutionTime.Milliseconds(),
			}
		}
		
		if testResult.StoredResult.RowsPerSecond > 0 {
			testSummary["stored_performance"] = gin.H{
				"rows_per_second": testResult.StoredResult.RowsPerSecond,
				"execution_time_ms": testResult.StoredResult.ExecutionTime.Milliseconds(),
			}
		}
		
		summary["test_results"].(map[string]gin.H)[testName] = testSummary
	}
	
	// Add storage analysis summary
	if result.StorageAnalysis.VirtualColumns > 0 || result.StorageAnalysis.StoredColumns > 0 {
		summary["storage_summary"] = gin.H{
			"virtual_columns": result.StorageAnalysis.VirtualColumns,
			"stored_columns": result.StorageAnalysis.StoredColumns,
			"estimated_savings_bytes": result.StorageAnalysis.EstimatedSavingsBytes,
			"savings_percent": result.StorageAnalysis.SavingsPercent,
			"efficiency_rating": result.StorageAnalysis.StorageEfficiency,
		}
	}
	
	return summary
}