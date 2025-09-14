package handlers

import (
	"net/http"

	"async-io-explorer/internal/models"
	"async-io-explorer/internal/services"

	"github.com/gin-gonic/gin"
)

type IOHandler struct {
	service *services.IOService
}

func NewIOHandler(service *services.IOService) *IOHandler {
	return &IOHandler{service: service}
}

// GetIOStatus returns current PostgreSQL I/O configuration
func (h *IOHandler) GetIOStatus(c *gin.Context) {
	status, err := h.service.GetIOStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get I/O status",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": status,
		"message": "Current PostgreSQL 18 I/O configuration",
	})
}

// GetIOStats returns current I/O statistics from pg_stat_io
func (h *IOHandler) GetIOStats(c *gin.Context) {
	stats, err := h.service.GetIOStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get I/O statistics",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate summary statistics
	var totalReads, totalWrites, totalReadBytes, totalWriteBytes int64
	for _, stat := range stats {
		totalReads += stat.Reads
		totalWrites += stat.Writes
		totalReadBytes += stat.ReadBytes
		totalWriteBytes += stat.WriteBytes
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"detailed_stats": stats,
			"summary": gin.H{
				"total_reads": totalReads,
				"total_writes": totalWrites,
				"total_read_bytes": totalReadBytes,
				"total_write_bytes": totalWriteBytes,
				"read_mb": float64(totalReadBytes) / (1024 * 1024),
				"write_mb": float64(totalWriteBytes) / (1024 * 1024),
			},
		},
		"message": "PostgreSQL 18 I/O statistics",
	})
}

// RunIOBenchmark executes an I/O performance benchmark
func (h *IOHandler) RunIOBenchmark(c *gin.Context) {
	var req models.BenchmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	// Set defaults
	if req.DataSizeMB == 0 {
		req.DataSizeMB = 100
	}
	if req.Iterations == 0 {
		req.Iterations = 5
	}
	if req.TestType == "" {
		req.TestType = "sequential_read"
	}
	
	result, err := h.service.RunIOBenchmark(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Benchmark failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate performance metrics
	throughputMBPerSec := result.ThroughputMBPerSec
	if throughputMBPerSec == 0 && result.BytesRead > 0 {
		throughputMBPerSec = float64(result.BytesRead) / (1024 * 1024) / result.Duration.Seconds()
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"benchmark_result": result,
			"performance_metrics": gin.H{
				"duration_seconds": result.Duration.Seconds(),
				"operations_per_second": result.OperationsPerSec,
				"throughput_mb_per_sec": throughputMBPerSec,
				"efficiency_score": h.calculateEfficiencyScore(result),
			},
		},
		"message": "I/O benchmark completed successfully",
	})
}

func (h *IOHandler) calculateEfficiencyScore(result *models.BenchmarkResult) float64 {
	// Simple efficiency scoring based on operations per second
	// This is a simplified metric - in practice you'd want more sophisticated scoring
	score := result.OperationsPerSec / 1000.0 // Normalize to reasonable scale
	if score > 100 {
		score = 100
	}
	return score
}