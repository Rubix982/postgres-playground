package handlers

import (
	"net/http"

	"async-io-explorer/internal/models"
	"async-io-explorer/internal/services"

	"github.com/gin-gonic/gin"
)

type ConfigHandler struct {
	service   *services.ConfigService
	ioService *services.IOService
}

func NewConfigHandler(service *services.ConfigService) *ConfigHandler {
	return &ConfigHandler{service: service}
}

// GetIOConfig retrieves current I/O configuration
func (h *ConfigHandler) GetIOConfig(c *gin.Context) {
	config, err := h.service.GetIOConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get I/O configuration",
			"details": err.Error(),
		})
		return
	}
	
	// Get system info for context
	systemInfo, err := h.service.GetSystemInfo()
	if err != nil {
		// Log error but continue with config
		systemInfo = &models.SystemInfo{
			AsyncIOSupported: true,
			IOUringSupported: false,
		}
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"current_config": config,
			"system_info": systemInfo,
			"recommendations": h.getConfigRecommendations(config, systemInfo),
		},
		"message": "Current PostgreSQL 18 I/O configuration",
	})
}

// UpdateIOConfig updates I/O configuration
func (h *ConfigHandler) UpdateIOConfig(c *gin.Context) {
	var config models.IOConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid configuration format",
			"details": err.Error(),
		})
		return
	}
	
	// Validate configuration values
	if err := h.validateIOConfig(config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid configuration values",
			"details": err.Error(),
		})
		return
	}
	
	err := h.service.UpdateIOConfig(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update I/O configuration",
			"details": err.Error(),
			"note": "Some settings may require superuser privileges or database restart",
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"updated_config": config,
			"warning": "Configuration updated. Some changes may require a database restart to take effect.",
		},
		"message": "I/O configuration updated successfully",
	})
}

// GetOptimizationRecommendations provides optimization recommendations
func (h *ConfigHandler) GetOptimizationRecommendations(c *gin.Context) {
	// Create IOService instance if not available
	if h.ioService == nil {
		// This is a workaround - in practice, you'd inject this properly
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "IOService not available",
		})
		return
	}
	
	recommendations, err := h.ioService.GetOptimizationRecommendations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get optimization recommendations",
			"details": err.Error(),
		})
		return
	}
	
	// Get current config for context
	currentConfig, err := h.service.GetIOConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get current configuration",
			"details": err.Error(),
		})
		return
	}
	
	// Categorize recommendations by priority
	highPriority := []models.OptimizationRecommendation{}
	mediumPriority := []models.OptimizationRecommendation{}
	lowPriority := []models.OptimizationRecommendation{}
	
	for _, rec := range recommendations {
		switch rec.Priority {
		case "high":
			highPriority = append(highPriority, rec)
		case "medium":
			mediumPriority = append(mediumPriority, rec)
		case "low":
			lowPriority = append(lowPriority, rec)
		}
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"current_config": currentConfig,
			"recommendations": gin.H{
				"high_priority": highPriority,
				"medium_priority": mediumPriority,
				"low_priority": lowPriority,
			},
			"summary": gin.H{
				"total_recommendations": len(recommendations),
				"high_priority_count": len(highPriority),
				"medium_priority_count": len(mediumPriority),
				"low_priority_count": len(lowPriority),
			},
		},
		"message": "Optimization recommendations generated",
	})
}

func (h *ConfigHandler) validateIOConfig(config models.IOConfig) error {
	// Validate I/O method
	validMethods := []string{"mmap", "worker_threads", "io_uring"}
	isValidMethod := false
	for _, method := range validMethods {
		if config.IOMethod == method {
			isValidMethod = true
			break
		}
	}
	if !isValidMethod {
		return gin.Error{Err: gin.H{"io_method": "must be one of: mmap, worker_threads, io_uring"}}
	}
	
	// Validate numeric ranges
	if config.IOCombineLimit < 1 || config.IOCombineLimit > 256 {
		return gin.Error{Err: gin.H{"io_combine_limit": "must be between 1 and 256"}}
	}
	
	if config.IOMaxCombineLimit < config.IOCombineLimit || config.IOMaxCombineLimit > 1024 {
		return gin.Error{Err: gin.H{"io_max_combine_limit": "must be >= io_combine_limit and <= 1024"}}
	}
	
	if config.EffectiveIOConcurrency < 0 || config.EffectiveIOConcurrency > 1000 {
		return gin.Error{Err: gin.H{"effective_io_concurrency": "must be between 0 and 1000"}}
	}
	
	if config.MaintenanceIOConcurrency < 0 || config.MaintenanceIOConcurrency > 1000 {
		return gin.Error{Err: gin.H{"maintenance_io_concurrency": "must be between 0 and 1000"}}
	}
	
	return nil
}

func (h *ConfigHandler) getConfigRecommendations(config *models.IOConfig, systemInfo *models.SystemInfo) []string {
	var recommendations []string
	
	// I/O method recommendations
	if systemInfo.IOUringSupported && config.IOMethod != "io_uring" {
		recommendations = append(recommendations, "Consider using io_uring for better performance on this system")
	}
	
	// Concurrency recommendations
	if config.EffectiveIOConcurrency < 8 {
		recommendations = append(recommendations, "Consider increasing effective_io_concurrency to 8-16 for better parallel I/O")
	}
	
	// Combine limit recommendations
	if config.IOCombineLimit < 16 {
		recommendations = append(recommendations, "Consider increasing io_combine_limit to 16-32 for better batching")
	}
	
	// System-specific recommendations
	if systemInfo.CPUCores > 4 && config.MaintenanceIOConcurrency < systemInfo.CPUCores {
		recommendations = append(recommendations, "Consider setting maintenance_io_concurrency closer to CPU core count for maintenance operations")
	}
	
	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Current configuration appears well-tuned for your system")
	}
	
	return recommendations
}