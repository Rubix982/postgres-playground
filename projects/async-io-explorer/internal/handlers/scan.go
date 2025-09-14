package handlers

import (
	"net/http"

	"async-io-explorer/internal/models"
	"async-io-explorer/internal/services"

	"github.com/gin-gonic/gin"
)

type ScanHandler struct {
	service *services.ScanService
}

func NewScanHandler(service *services.ScanService) *ScanHandler {
	return &ScanHandler{service: service}
}

// TestSequentialScan performs a sequential scan performance test
func (h *ScanHandler) TestSequentialScan(c *gin.Context) {
	var req models.ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Set defaults
	if req.TableSize == 0 {
		req.TableSize = 100000
	}
	if req.TestName == "" {
		req.TestName = "sequential_scan_test"
	}
	
	result, err := h.service.TestSequentialScan(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Sequential scan test failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate performance metrics
	scanRate := float64(result.RowsScanned) / result.ExecutionTime.Seconds()
	efficiency := float64(result.RowsReturned) / float64(result.RowsScanned) * 100
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"scan_result": result,
			"performance_metrics": gin.H{
				"scan_rate_rows_per_sec": scanRate,
				"selectivity_percent": efficiency,
				"execution_time_seconds": result.ExecutionTime.Seconds(),
				"buffer_hit_ratio": h.calculateBufferHitRatio(result),
			},
		},
		"message": "Sequential scan test completed successfully",
	})
}

// TestBitmapScan performs a bitmap heap scan performance test
func (h *ScanHandler) TestBitmapScan(c *gin.Context) {
	var req models.ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Set defaults
	if req.TableSize == 0 {
		req.TableSize = 100000
	}
	if req.TestName == "" {
		req.TestName = "bitmap_scan_test"
	}
	
	result, err := h.service.TestBitmapScan(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Bitmap scan test failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate performance metrics
	scanRate := float64(result.RowsScanned) / result.ExecutionTime.Seconds()
	selectivity := float64(result.RowsReturned) / float64(result.RowsScanned) * 100
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"scan_result": result,
			"performance_metrics": gin.H{
				"scan_rate_rows_per_sec": scanRate,
				"selectivity_percent": selectivity,
				"execution_time_seconds": result.ExecutionTime.Seconds(),
				"buffer_hit_ratio": h.calculateBufferHitRatio(result),
				"bitmap_efficiency": h.calculateBitmapEfficiency(result),
			},
		},
		"message": "Bitmap scan test completed successfully",
	})
}

// CompareScanMethods compares different scan method performance
func (h *ScanHandler) CompareScanMethods(c *gin.Context) {
	results, err := h.service.CompareScanMethods()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Scan comparison failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate comparative metrics
	comparison := make(map[string]interface{})
	var fastestScan string
	var fastestTime float64 = -1
	
	for scanType, result := range results {
		execTime := result.ExecutionTime.Seconds()
		scanRate := float64(result.RowsScanned) / execTime
		
		comparison[scanType] = gin.H{
			"execution_time_seconds": execTime,
			"scan_rate_rows_per_sec": scanRate,
			"rows_returned": result.RowsReturned,
			"buffer_hit_ratio": h.calculateBufferHitRatio(result),
		}
		
		if fastestTime < 0 || execTime < fastestTime {
			fastestTime = execTime
			fastestScan = scanType
		}
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"scan_results": results,
			"comparison": comparison,
			"analysis": gin.H{
				"fastest_method": fastestScan,
				"fastest_time_seconds": fastestTime,
				"recommendation": h.getScanRecommendation(results),
			},
		},
		"message": "Scan method comparison completed successfully",
	})
}

func (h *ScanHandler) calculateBufferHitRatio(result *models.ScanResult) float64 {
	total := result.BuffersHit + result.BuffersRead
	if total == 0 {
		return 0
	}
	return float64(result.BuffersHit) / float64(total) * 100
}

func (h *ScanHandler) calculateBitmapEfficiency(result *models.ScanResult) float64 {
	// Bitmap scan efficiency based on selectivity and execution time
	if result.RowsScanned == 0 {
		return 0
	}
	selectivity := float64(result.RowsReturned) / float64(result.RowsScanned)
	timeScore := 1.0 / (result.ExecutionTime.Seconds() + 1.0) // +1 to avoid division by zero
	return selectivity * timeScore * 100
}

func (h *ScanHandler) getScanRecommendation(results map[string]*models.ScanResult) string {
	if len(results) == 0 {
		return "No results available for recommendation"
	}
	
	// Simple recommendation logic
	seqResult, hasSeq := results["sequential"]
	bitmapResult, hasBitmap := results["bitmap"]
	indexResult, hasIndex := results["index"]
	
	if hasIndex && indexResult.ExecutionTime < 100*1000*1000 { // Less than 100ms
		return "Index scan is optimal for selective queries"
	}
	
	if hasBitmap && hasSeq {
		if bitmapResult.ExecutionTime < seqResult.ExecutionTime {
			return "Bitmap scan is more efficient for this selectivity"
		} else {
			return "Sequential scan is more efficient for this data size"
		}
	}
	
	if hasSeq {
		return "Sequential scan is suitable for full table access"
	}
	
	return "Results available but recommendation logic needs more data"
}