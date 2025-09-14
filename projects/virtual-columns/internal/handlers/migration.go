package handlers

import (
	"net/http"

	"virtual-columns/internal/models"
	"virtual-columns/internal/services"

	"github.com/gin-gonic/gin"
)

type MigrationHandler struct {
	service *services.MigrationService
}

func NewMigrationHandler(service *services.MigrationService) *MigrationHandler {
	return &MigrationHandler{service: service}
}

// ConvertToVirtual converts stored generated columns to virtual
func (h *MigrationHandler) ConvertToVirtual(c *gin.Context) {
	var req services.ConvertToVirtualRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	result, err := h.service.ConvertToVirtual(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Conversion to virtual failed",
			"details": err.Error(),
		})
		return
	}
	
	status := http.StatusOK
	if !result.DryRun && result.Success {
		status = http.StatusOK
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"migration_result": result,
			"operation": "convert_to_virtual",
			"postgresql_18_benefit": gin.H{
				"default_behavior": "Virtual columns are now the default in PostgreSQL 18",
				"storage_savings": "Converting to virtual eliminates storage overhead",
				"write_performance": "Faster writes with virtual columns (no computation during INSERT/UPDATE)",
			},
		},
		"message": h.getConversionMessage(result),
	}
	
	c.JSON(status, response)
}

// ConvertToStored converts virtual generated columns to stored
func (h *MigrationHandler) ConvertToStored(c *gin.Context) {
	var req services.ConvertToStoredRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	result, err := h.service.ConvertToStored(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Conversion to stored failed",
			"details": err.Error(),
		})
		return
	}
	
	status := http.StatusOK
	if !result.DryRun && result.Success {
		status = http.StatusOK
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"migration_result": result,
			"operation": "convert_to_stored",
			"postgresql_18_context": gin.H{
				"virtual_default": "While virtual is the default in PG18, stored may be preferred for frequent reads",
				"read_performance": "Stored columns provide faster reads (pre-computed values)",
				"indexing_capability": "Stored columns can be indexed, virtual columns have limited index support",
			},
		},
		"message": h.getConversionMessage(result),
	}
	
	c.JSON(status, response)
}

// AnalyzeMigrationImpact analyzes the impact of potential migrations
func (h *MigrationHandler) AnalyzeMigrationImpact(c *gin.Context) {
	analysis, err := h.service.AnalyzeMigrationImpact()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Migration impact analysis failed",
			"details": err.Error(),
		})
		return
	}
	
	// Calculate migration priority based on analysis
	priority := "low"
	if len(analysis.MigrationCandidates) > 5 {
		priority = "high"
	} else if len(analysis.MigrationCandidates) > 2 {
		priority = "medium"
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"migration_analysis": analysis,
			"summary": gin.H{
				"current_virtual_columns": analysis.CurrentVirtualColumns,
				"current_stored_columns": analysis.CurrentStoredColumns,
				"migration_candidates": len(analysis.MigrationCandidates),
				"migration_priority": priority,
			},
			"postgresql_18_insights": gin.H{
				"virtual_default_advantage": "PostgreSQL 18's virtual-first approach reduces storage overhead automatically",
				"migration_benefits": gin.H{
					"storage_reduction": "Converting stored to virtual can reduce storage by 5-15% per column",
					"write_performance": "Virtual columns improve write performance (no computation overhead)",
					"maintenance_reduction": "Less storage means faster backups, vacuum, and replication",
				},
				"when_to_keep_stored": []string{
					"Frequently queried columns with complex calculations",
					"Columns that need to be indexed",
					"Read-heavy workloads where computation cost is significant",
				},
			},
		},
		"message": "Migration impact analysis completed successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// GetMigrationRecommendations provides specific migration recommendations
func (h *MigrationHandler) GetMigrationRecommendations(c *gin.Context) {
	analysis, err := h.service.AnalyzeMigrationImpact()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate recommendations",
			"details": err.Error(),
		})
		return
	}
	
	// Generate specific recommendations based on analysis
	recommendations := h.generateDetailedRecommendations(analysis)
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"recommendations": recommendations,
			"migration_strategy": gin.H{
				"phase_1": "Convert simple calculation columns to virtual (low risk)",
				"phase_2": "Evaluate frequently-accessed stored columns for conversion",
				"phase_3": "Optimize remaining stored columns based on usage patterns",
			},
			"postgresql_18_migration_path": gin.H{
				"current_approach": "Analyze existing stored columns for virtual conversion opportunities",
				"default_for_new": "Use virtual columns as default for new generated columns (PG18 behavior)",
				"performance_monitoring": "Monitor query performance after conversion to validate decisions",
			},
		},
		"message": "Migration recommendations generated successfully",
	}
	
	c.JSON(http.StatusOK, response)
}

// PreviewMigration shows what would happen during a migration without making changes
func (h *MigrationHandler) PreviewMigration(c *gin.Context) {
	var req struct {
		TableName    string `json:"table_name" binding:"required"`
		ColumnName   string `json:"column_name" binding:"required"`
		TargetType   string `json:"target_type" binding:"required,oneof=virtual stored"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	var result *services.MigrationResult
	var err error
	
	if req.TargetType == "virtual" {
		result, err = h.service.ConvertToVirtual(services.ConvertToVirtualRequest{
			TableName:  req.TableName,
			ColumnName: req.ColumnName,
			DryRun:     true,
		})
	} else {
		result, err = h.service.ConvertToStored(services.ConvertToStoredRequest{
			TableName:  req.TableName,
			ColumnName: req.ColumnName,
			DryRun:     true,
		})
	}
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Migration preview failed",
			"details": err.Error(),
		})
		return
	}
	
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"preview": result,
			"migration_plan": gin.H{
				"table": req.TableName,
				"column": req.ColumnName,
				"current_type": h.getOppositeType(req.TargetType),
				"target_type": req.TargetType,
				"estimated_impact": result.EstimatedImpact,
			},
			"postgresql_18_considerations": gin.H{
				"virtual_benefits": "Storage savings, faster writes, automatic optimization",
				"stored_benefits": "Faster reads, full indexing support, pre-computed values",
				"migration_safety": "Dry run completed - no actual changes made to database",
			},
		},
		"message": "Migration preview completed successfully - no changes made",
	}
	
	c.JSON(http.StatusOK, response)
}

func (h *MigrationHandler) getConversionMessage(result *services.MigrationResult) string {
	if result.DryRun {
		return "Dry run completed successfully - no changes made to database"
	}
	
	if result.Success {
		return result.Message
	}
	
	return "Migration completed with warnings - check details for more information"
}

func (h *MigrationHandler) getOppositeType(targetType string) string {
	if targetType == "virtual" {
		return "stored"
	}
	return "virtual"
}

func (h *MigrationHandler) generateDetailedRecommendations(analysis *models.MigrationAnalysis) []gin.H {
	recommendations := make([]gin.H, 0)
	
	// High-priority recommendations
	if len(analysis.MigrationCandidates) > 5 {
		recommendations = append(recommendations, gin.H{
			"priority": "high",
			"category": "storage_optimization",
			"title": "Significant Storage Savings Available",
			"description": "Multiple stored columns identified for virtual conversion",
			"action": "Consider converting simple stored columns to virtual for immediate storage savings",
			"postgresql_18_benefit": "Leverage PG18's virtual-first approach for automatic optimization",
		})
	}
	
	// Performance recommendations
	if analysis.CurrentStoredColumns > analysis.CurrentVirtualColumns {
		recommendations = append(recommendations, gin.H{
			"priority": "medium",
			"category": "performance_optimization", 
			"title": "Balance Column Types for Optimal Performance",
			"description": "Current setup favors stored columns, which may impact write performance",
			"action": "Evaluate which stored columns could be converted to virtual",
			"postgresql_18_benefit": "Virtual columns are now the default, providing better write performance",
		})
	}
	
	// Migration strategy recommendations
	recommendations = append(recommendations, gin.H{
		"priority": "low",
		"category": "migration_strategy",
		"title": "Phased Migration Approach",
		"description": "Implement gradual migration to minimize risk",
		"action": "Start with low-risk columns and monitor performance impact",
		"postgresql_18_benefit": "Easy conversion between virtual and stored allows for iterative optimization",
	})
	
	return recommendations
}