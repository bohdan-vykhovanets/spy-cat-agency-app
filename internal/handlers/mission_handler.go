package handler

import (
	"errors"
	"net/http"

	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/models"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/service"
	"github.com/gin-gonic/gin"
)

type MissionHandler struct {
	service service.MissionService
}

func NewMissionHandler(s service.MissionService) *MissionHandler {
	return &MissionHandler{service: s}
}

func (h *MissionHandler) RegisterMissionRoutes(router *gin.RouterGroup) {
	missions := router.Group("/missions")
	{
		missions.POST("/", h.CreateMission)
		missions.GET("/:id", h.GetMission)
		missions.GET("/", h.ListMissions)
		missions.DELETE("/:id", h.DeleteMission)
		missions.POST("/:id/assign-cat", h.AssignCat)
		missions.POST("/:id/targets", h.AddTarget)
	}

	targets := router.Group("/targets")
	{
		targets.DELETE("/:id", h.DeleteTarget)
		targets.PATCH("/:id/notes", h.UpdateNotes)
		targets.POST("/:id/complete", h.CompleteTarget)
	}
}

type CreateTargetRequest struct {
	Name    string `json:"name" binding:"required"`
	Country string `json:"country" binding:"required"`
	Notes   string `json:"notes"`
}

type CreateMissionRequest struct {
	Targets []CreateTargetRequest `json:"targets" binding:"required,min=1,max=3,dive"`
}

// CreateMission godoc
// @Summary Create a new Mission
// @Description Creates a mission with 1 to 3 initial targets.
// @Tags Missions
// @Accept json
// @Produce json
// @Param mission body CreateMissionRequest true "Mission and Targets to create"
// @Success 201 {object} models.Mission
// @Failure 400 {object} HTTPError "Invalid request body"
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /missions [post]
func (h *MissionHandler) CreateMission(c *gin.Context) {
	var req CreateMissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, HTTPError{Message: err.Error()})
		return
	}

	var targets []models.Target
	for _, t := range req.Targets {
		targets = append(targets, models.Target{
			Name:    t.Name,
			Country: t.Country,
			Notes:   t.Notes,
		})
	}

	mission, err := h.service.CreateMission(targets)
	if err != nil {
		// In a real app, you'd have a more sophisticated error mapping
		c.JSON(http.StatusInternalServerError, HTTPError{Message: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, mission)
}

// GetMission godoc
// @Summary Get a single Mission
// @Description Retrieves a mission, its assigned cat (if any), and all its targets.
// @Tags Missions
// @Produce json
// @Param id path string true "Mission ID (UUID)"
// @Success 200 {object} models.Mission
// @Failure 404 {object} HTTPError "Mission not found"
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /missions/{id} [get]
func (h *MissionHandler) GetMission(c *gin.Context) {
	id := c.Param("id")
	mission, err := h.service.GetMission(id)
	if err != nil {
		if errors.Is(err, service.ErrMissionNotFound) {
			c.JSON(http.StatusNotFound, HTTPError{Message: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, HTTPError{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, mission)
}

// ListMissions godoc
// @Summary List all Missions
// @Description Retrieves a list of all missions, including their assigned cat (if any) and all associated targets.
// @Tags Missions
// @Produce json
// @Success 200 {array} models.Mission
// @Failure 500 {object} handler.HTTPError "Internal server error"
// @Router /missions [get]
func (h *MissionHandler) ListMissions(c *gin.Context) {
	missions, err := h.service.ListMissions()
	if err != nil {
		handleMissionError(c, err)
		return
	}
	c.JSON(http.StatusOK, missions)
}

// DeleteMission godoc
// @Summary Delete a Mission
// @Description Deletes a mission. Fails if a cat is currently assigned.
// @Tags Missions
// @Param id path string true "Mission ID (UUID)"
// @Success 204 "No Content"
// @Failure 404 {object} HTTPError "Mission not found"
// @Failure 409 {object} HTTPError "Mission is assigned to a cat"
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /missions/{id} [delete]
func (h *MissionHandler) DeleteMission(c *gin.Context) {
	id := c.Param("id")
	err := h.service.DeleteMission(id)
	if err != nil {
		handleMissionError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type AssignCatRequest struct {
	CatID string `json:"catId" binding:"required,uuid"`
}

// AssignCat godoc
// @Summary Assign a Cat to a Mission
// @Description Assigns an available cat to an uncompleted mission.
// @Tags Missions
// @Accept json
// @Param id path string true "Mission ID (UUID)"
// @Param cat body AssignCatRequest true "Cat ID to assign"
// @Success 200 "OK"
// @Failure 400 {object} HTTPError "Invalid request body"
// @Failure 404 {object} HTTPError "Mission not found"
// @Failure 409 {object} HTTPError "Cat is not available"
// @Failure 403 {object} HTTPError "Mission is already completed"
// @Router /missions/{id}/assign-cat [post]
func (h *MissionHandler) AssignCat(c *gin.Context) {
	missionID := c.Param("id")
	var req AssignCatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, HTTPError{Message: err.Error()})
		return
	}
	err := h.service.AssignCatToMission(missionID, req.CatID)
	if err != nil {
		handleMissionError(c, err)
		return
	}
	c.Status(http.StatusOK)
}

// AddTarget godoc
// @Summary Add a Target to a Mission
// @Description Adds a new target to an existing, uncompleted mission. Fails if the mission already has 3 targets.
// @Tags Missions
// @Accept json
// @Param id path string true "Mission ID (UUID)"
// @Param target body CreateTargetRequest true "Target to add"
// @Success 201 {object} models.Target
// @Failure 400 {object} HTTPError "Invalid request body"
// @Failure 404 {object} HTTPError "Mission not found"
// @Failure 409 {object} HTTPError "Mission already has 3 targets"
// @Failure 403 {object} HTTPError "Mission is already completed"
// @Router /missions/{id}/targets [post]
func (h *MissionHandler) AddTarget(c *gin.Context) {
	missionID := c.Param("id")
	var req CreateTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, HTTPError{Message: err.Error()})
		return
	}
	target := models.Target{Name: req.Name, Country: req.Country, Notes: req.Notes}
	newTarget, err := h.service.AddTargetToMission(missionID, target)
	if err != nil {
		handleMissionError(c, err)
		return
	}
	c.JSON(http.StatusCreated, newTarget)
}

// DeleteTarget godoc
// @Summary Delete a Target
// @Description Deletes an uncompleted target from a mission.
// @Tags Targets
// @Param id path string true "Target ID (UUID)"
// @Success 204 "No Content"
// @Failure 403 {object} HTTPError "Target is already completed"
// @Failure 404 {object} HTTPError "Target not found"
// @Router /targets/{id} [delete]
func (h *MissionHandler) DeleteTarget(c *gin.Context) {
	id := c.Param("id")
	err := h.service.DeleteTargetFromMission(id)
	if err != nil {
		handleMissionError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type UpdateNotesRequest struct {
	Notes string `json:"notes"`
}

// UpdateNotes godoc
// @Summary Update Target Notes
// @Description Updates the notes for an uncompleted target on an uncompleted mission.
// @Tags Targets
// @Accept json
// @Param id path string true "Target ID (UUID)"
// @Param notes body UpdateNotesRequest true "New notes"
// @Success 204 "No Content"
// @Failure 400 {object} HTTPError "Invalid request body"
// @Failure 403 {object} HTTPError "Target or Mission is already completed"
// @Failure 404 {object} HTTPError "Target not found"
// @Router /targets/{id}/notes [patch]
func (h *MissionHandler) UpdateNotes(c *gin.Context) {
	id := c.Param("id")
	var req UpdateNotesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, HTTPError{Message: err.Error()})
		return
	}
	err := h.service.UpdateTargetNotes(id, req.Notes)
	if err != nil {
		handleMissionError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// CompleteTarget godoc
// @Summary Mark a Target as complete
// @Description Marks a target as complete. If all targets on a mission are complete, the mission is also marked complete.
// @Tags Targets
// @Param id path string true "Target ID (UUID)"
// @Success 200 "OK"
// @Failure 404 {object} HTTPError "Target not found"
// @Router /targets/{id}/complete [post]
func (h *MissionHandler) CompleteTarget(c *gin.Context) {
	id := c.Param("id")
	err := h.service.CompleteTarget(id)
	if err != nil {
		handleMissionError(c, err)
		return
	}
	c.Status(http.StatusOK)
}

// handleMissionError is a helper to map service errors to HTTP status codes.
func handleMissionError(c *gin.Context, err error) {
	switch err {
	case service.ErrMissionNotFound, service.ErrTargetNotFound:
		c.JSON(http.StatusNotFound, HTTPError{Message: err.Error()})
	case service.ErrCatNotAvailable, service.ErrMissionAssigned, service.ErrTooManyTargets:
		c.JSON(http.StatusConflict, HTTPError{Message: err.Error()})
	case service.ErrMissionCompleted, service.ErrTargetCompleted:
		c.JSON(http.StatusForbidden, HTTPError{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, HTTPError{Message: "An unexpected error occurred"})
	}
}
