package handlers

import (
	"net/http"

	"virtual-columns/internal/models"
	"virtual-columns/internal/services"

	"github.com/gin-gonic/gin"
)

type ColumnHandler struct {
	service *services.ColumnService
}

func NewColumnHandler(service *services.ColumnService) *ColumnHandler {
	return &ColumnHandler{service: service}
}

// ListVirtualColumns returns all virtual generated columns
func (h *ColumnHandler) ListVirtualColumns(c *gin.Context) {
	columns, err := h.service.ListVirtualColumns()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list virtual columns",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": columns,
		"count": len(columns),
		"message": "Virtual generated columns retrieved successfully",
	})
}

// ListStoredColumns returns all stored generated columns
func (h *ColumnHandler) ListStoredColumns(c *gin.Context) {
	columns, err := h.service.ListStoredColumns()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list stored columns",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": columns,
		"count": len(columns),
		"message": "Stored generated columns retrieved successfully",
	})
}

// CreateColumn creates a new table with virtual and/or stored columns
func (h *ColumnHandler) CreateColumn(c *gin.Context) {
	var req models.CreateColumnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	err := h.service.CreateColumn(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create table with generated columns",
			"details": err.Error(),
		})
		return
	}
	
	// Prepare response with PostgreSQL 18 information
	response := gin.H{
		"status": "success",
		"data": gin.H{
			"table_name": req.TableName,
			"base_columns": len(req.BaseColumns),
			"generated_columns": len(req.GeneratedColumns),
			"postgresql_18_note": "Virtual columns are now the default in PostgreSQL 18",
		},
		"message": "Table with generated columns created successfully",
	}
	
	// Add column type breakdown
	virtualCount := 0
	storedCount := 0
	for _, col := range req.GeneratedColumns {
		if col.Type == "" || col.Type == "VIRTUAL" {
			virtualCount++
		} else {
			storedCount++
		}
	}
	
	response["data"].(gin.H)["virtual_columns"] = virtualCount
	response["data"].(gin.H)["stored_columns"] = storedCount
	
	c.JSON(http.StatusCreated, response)
}

// ConvertColumn converts between virtual and stored generated columns
func (h *ColumnHandler) ConvertColumn(c *gin.Context) {
	var req models.ConvertColumnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}
	
	result, err := h.service.ConvertColumn(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Column conversion failed",
			"details": err.Error(),
		})
		return
	}
	
	// Determine response status
	status := http.StatusOK
	if result.Success && !result.DryRun {
		status = http.StatusOK
	} else if result.DryRun {
		status = http.StatusOK
	}
	
	response := gin.H{
		"status": "success",
		"data": result,
		"message": h.getConversionMessage(result),
	}
	
	c.JSON(status, response)
}

func (h *ColumnHandler) getConversionMessage(result *services.ConvertColumnResult) string {
	if result.DryRun {
		return "Dry run completed - no changes made"
	}
	
	if result.Success {
		return result.Message
	}
	
	return "Conversion completed with warnings"
}