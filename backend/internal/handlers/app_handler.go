package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"vibe-apps-backend/db"

	"github.com/gin-gonic/gin"
)

type AppHandler struct {
	queries db.Querier
}

func NewAppHandler(queries db.Querier) *AppHandler {
	return &AppHandler{queries: queries}
}

type CreateAppRequest struct {
	Name              string   `json:"name" binding:"required"`
	Idea              string   `json:"idea"`
	Repo              string   `json:"repo"`
	Status            string   `json:"status"`
	CompletionPercent int32    `json:"completion_percent"`
	Tags              []string `json:"tags"`
	Notes             string   `json:"notes"`
}

type UpdateAppRequest struct {
	Name              string   `json:"name" binding:"required"`
	Idea              string   `json:"idea"`
	Repo              string   `json:"repo"`
	Status            string   `json:"status"`
	CompletionPercent int32    `json:"completion_percent"`
	Tags              []string `json:"tags"`
	Notes             string   `json:"notes"`
}

func (h *AppHandler) GetApps(c *gin.Context) {
	status := c.Query("status")

	var apps []db.App
	var err error

	if status != "" {
		apps, err = h.queries.GetAppsByStatus(c.Request.Context(), sql.NullString{String: status, Valid: true})
	} else {
		apps, err = h.queries.GetApps(c.Request.Context())
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, apps)
}

func (h *AppHandler) GetApp(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid app ID"})
		return
	}

	app, err := h.queries.GetApp(c.Request.Context(), int32(id))
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, app)
}

func (h *AppHandler) CreateApp(c *gin.Context) {
	var req CreateAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status
	if req.Status == "" {
		req.Status = "idea"
	}

	validStatuses := map[string]bool{
		"idea":        true,
		"in_progress": true,
		"completed":   true,
		"archived":    true,
	}

	if !validStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
		return
	}

	// Validate completion percent
	if req.CompletionPercent < 0 || req.CompletionPercent > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Completion percent must be between 0 and 100"})
		return
	}

	params := db.CreateAppParams{
		Name:              req.Name,
		Idea:              sql.NullString{String: req.Idea, Valid: req.Idea != ""},
		Repo:              sql.NullString{String: req.Repo, Valid: req.Repo != ""},
		Status:            sql.NullString{String: req.Status, Valid: true},
		CompletionPercent: sql.NullInt32{Int32: req.CompletionPercent, Valid: true},
		Tags:              req.Tags,
		Notes:             sql.NullString{String: req.Notes, Valid: req.Notes != ""},
	}

	app, err := h.queries.CreateApp(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, app)
}

func (h *AppHandler) UpdateApp(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid app ID"})
		return
	}

	var req UpdateAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status
	validStatuses := map[string]bool{
		"idea":        true,
		"in_progress": true,
		"completed":   true,
		"archived":    true,
	}

	if !validStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
		return
	}

	// Validate completion percent
	if req.CompletionPercent < 0 || req.CompletionPercent > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Completion percent must be between 0 and 100"})
		return
	}

	params := db.UpdateAppParams{
		ID:                int32(id),
		Name:              req.Name,
		Idea:              sql.NullString{String: req.Idea, Valid: req.Idea != ""},
		Repo:              sql.NullString{String: req.Repo, Valid: req.Repo != ""},
		Status:            sql.NullString{String: req.Status, Valid: true},
		CompletionPercent: sql.NullInt32{Int32: req.CompletionPercent, Valid: true},
		Tags:              req.Tags,
		Notes:             sql.NullString{String: req.Notes, Valid: req.Notes != ""},
	}

	app, err := h.queries.UpdateApp(c.Request.Context(), params)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, app)
}

func (h *AppHandler) DeleteApp(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid app ID"})
		return
	}

	err = h.queries.DeleteApp(c.Request.Context(), int32(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "App deleted successfully"})
}
