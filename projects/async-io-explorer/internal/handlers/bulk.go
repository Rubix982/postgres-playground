package handlers

import (
	"net/http"

	"async-io-explorer/internal/services"

	"github.com/gin-gonic/gin"
)

type BulkHandler struct {
	service *services.BulkService
}

func NewBulkHandler(service *services.BulkService) *BulkHandler {
	return &BulkHandler{service: service}
}

// TestBulkInsert performs a bulk insert performance test
func (h *BulkHandler) TestBulkInsert(c *gin.Context) {
	var req services.BulkInsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Set defaults
	if req.RowCount == 0 {
		req.RowCount = 10000
	}
	if req.BatchSize == 0 {
		req.BatchSize = 1000
	}
	
	result, err := h.service.TestBulkInsert(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Bulk insert test failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate performance insights
	batchCount := (req.RowCount + req.BatchSize - 1) / req.BatchSize
	avgBatchTime := result.ExecutionTime.Seconds() / float64(batchCount)
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"bulk_result": result,
			"test_parameters": gin.H{
				"total_rows": req.RowCount,
				"batch_size": req.BatchSize,
				"batch_count": batchCount,
			},
			"performance_metrics": gin.H{
				"total_time_seconds": result.ExecutionTime.Seconds(),
				"throughput_rows_per_sec": result.ThroughputPerSec,
				"avg_batch_time_seconds": avgBatchTime,
				"efficiency_score": h.calculateInsertEfficiency(result),
			},
		},
		"message": "Bulk insert test completed successfully",
	})
}

// TestBulkUpdate performs a bulk update performance test
func (h *BulkHandler) TestBulkUpdate(c *gin.Context) {
	var req services.BulkUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Set defaults
	if req.RowCount == 0 {
		req.RowCount = 10000
	}
	if req.UpdateRatio == 0 {
		req.UpdateRatio = 0.5 // Update 50% of rows by default
	}
	
	result, err := h.service.TestBulkUpdate(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Bulk update test failed",
			"details": err.Error(),
		})
		return
	}
	
	expectedUpdates := int64(float64(req.RowCount) * req.UpdateRatio)
	updateEfficiency := float64(result.RowsAffected) / float64(expectedUpdates) * 100
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"bulk_result": result,
			"test_parameters": gin.H{
				"total_table_rows": req.RowCount,
				"update_ratio": req.UpdateRatio,
				"expected_updates": expectedUpdates,
			},
			"performance_metrics": gin.H{
				"total_time_seconds": result.ExecutionTime.Seconds(),
				"throughput_rows_per_sec": result.ThroughputPerSec,
				"update_efficiency_percent": updateEfficiency,
				"rows_per_second": result.ThroughputPerSec,
			},
		},
		"message": "Bulk update test completed successfully",
	})
}

// TestVacuumAnalyze performs a VACUUM/ANALYZE performance test
func (h *BulkHandler) TestVacuumAnalyze(c *gin.Context) {
	var req services.VacuumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Default to VACUUM ANALYZE if not specified
	if !req.Analyze {
		req.Analyze = true
	}
	
	result, err := h.service.TestVacuumAnalyze(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "VACUUM/ANALYZE test failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate maintenance metrics
	var maintenanceType string
	if req.Analyze {
		maintenanceType = "VACUUM ANALYZE"
	} else {
		maintenanceType = "VACUUM"
	}
	
	if req.TableName != "" {
		maintenanceType += " " + req.TableName
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"vacuum_result": result,
			"test_parameters": gin.H{
				"operation": maintenanceType,
				"table_name": req.TableName,
				"analyze_enabled": req.Analyze,
				"verbose_output": req.Verbose,
			},
			"performance_metrics": gin.H{
				"total_time_seconds": result.ExecutionTime.Seconds(),
				"rows_processed": result.RowsAffected,
				"processing_rate": result.ThroughputPerSec,
				"efficiency_score": h.calculateMaintenanceEfficiency(result),
			},
		},
		"message": "VACUUM/ANALYZE test completed successfully",
	})
}

func (h *BulkHandler) calculateInsertEfficiency(result *services.BulkOperationResult) float64 {
	// Calculate efficiency based on throughput
	// Benchmark: 10,000 rows/sec is considered good performance
	benchmarkThroughput := 10000.0
	efficiency := (result.ThroughputPerSec / benchmarkThroughput) * 100
	
	if efficiency > 100 {
		efficiency = 100
	}
	
	return efficiency
}

func (h *BulkHandler) calculateMaintenanceEfficiency(result *services.BulkOperationResult) float64 {
	// Calculate maintenance efficiency based on rows processed per second
	if result.RowsAffected == 0 {
		return 100 // VACUUM without specific table is considered successful
	}
	
	// Benchmark: 5,000 rows/sec for maintenance operations
	benchmarkThroughput := 5000.0
	efficiency := (result.ThroughputPerSec / benchmarkThroughput) * 100
	
	if efficiency > 100 {
		efficiency = 100
	}
	
	return efficiency
}