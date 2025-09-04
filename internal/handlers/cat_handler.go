package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/models"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/service"
	"github.com/gin-gonic/gin"
)

type CatHandler struct {
	service service.CatService
}

func NewCatHandler(s service.CatService) *CatHandler {
	return &CatHandler{service: s}
}

func (h *CatHandler) RegisterCatRoutes(router *gin.RouterGroup) {
	cats := router.Group("/cats")
	cats.POST("/", h.CreateCat)
	cats.GET("/", h.ListCats)
	cats.GET("/:id", h.GetCat)
	cats.PATCH("/:id", h.UpdateCatSalary)
	cats.DELETE("/:id", h.DeleteCat)
}

type CreateCatRequest struct {
	Name            string  `json:"name" binding:"required"`
	ExperienceYears int     `json:"experienceYears" binding:"required,min=0"`
	Breed           string  `json:"breed" binding:"required"`
	Salary          float64 `json:"salary" binding:"required,gt=0"`
}

// CreateCat godoc
// @Summary Create a new Spy Cat
// @Description Adds a new spy cat to the agency roster. Breed is validated against TheCatAPI.
// @Tags Cats
// @Accept json
// @Produce json
// @Param cat body CreateCatRequest true "Cat to create"
// @Success 201 {object} models.Cat
// @Failure 400 {object} HTTPError "Invalid request body or invalid cat breed"
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /cats [post]
func (h *CatHandler) CreateCat(c *gin.Context) {
	var req CreateCatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, HTTPError{Message: err.Error()})
		return
	}

	cat := models.Cat{
		Name:            req.Name,
		ExperienceYears: req.ExperienceYears,
		Breed:           req.Breed,
		Salary:          req.Salary,
	}

	newCat, err := h.service.CreateCat(cat)
	if err != nil {
		if errors.Is(err, service.ErrInvalidBreed) {
			c.JSON(http.StatusBadRequest, HTTPError{Message: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, HTTPError{Message: "Failed to create cat"})
		return
	}

	c.JSON(http.StatusCreated, newCat)
}

// ListCats godoc
// @Summary List all Spy Cats
// @Description Retrieves a list of all spy cats in the system.
// @Tags Cats
// @Produce json
// @Success 200 {array} models.Cat
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /cats [get]
func (h *CatHandler) ListCats(c *gin.Context) {
	cats, err := h.service.ListCats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, HTTPError{Message: "Failed to retrieve cats"})
		return
	}
	c.JSON(http.StatusOK, cats)
}

// GetCat godoc
// @Summary Get a single Spy Cat
// @Description Retrieves a single spy cat by its UUID.
// @Tags Cats
// @Produce json
// @Param id path string true "Cat ID (UUID)"
// @Success 200 {object} models.Cat
// @Failure 404 {object} HTTPError "Cat not found"
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /cats/{id} [get]
func (h *CatHandler) GetCat(c *gin.Context) {
	id := c.Param("id")
	cat, err := h.service.GetCatByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, HTTPError{Message: "Cat not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, HTTPError{Message: "Failed to retrieve cat"})
		return
	}
	c.JSON(http.StatusOK, cat)
}

type UpdateCatSalaryRequest struct {
	Salary float64 `json:"salary" binding:"required,gt=0"`
}

// UpdateCatSalary godoc
// @Summary Update a Spy Cat's salary
// @Description Updates the salary for a specific spy cat.
// @Tags Cats
// @Accept json
// @Param id path string true "Cat ID (UUID)"
// @Param salary body UpdateCatSalaryRequest true "New salary"
// @Success 204 "No Content"
// @Failure 400 {object} HTTPError "Invalid request body"
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /cats/{id} [patch]
func (h *CatHandler) UpdateCatSalary(c *gin.Context) {
	id := c.Param("id")
	var req UpdateCatSalaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, HTTPError{Message: err.Error()})
		return
	}

	err := h.service.UpdateCatSalary(id, req.Salary)
	if err != nil {
		c.JSON(http.StatusInternalServerError, HTTPError{Message: "Failed to update cat salary"})
		return
	}
	c.Status(http.StatusNoContent)
}

// DeleteCat godoc
// @Summary Delete a Spy Cat
// @Description Removes a spy cat from the system.
// @Tags Cats
// @Param id path string true "Cat ID (UUID)"
// @Success 204 "No Content"
// @Failure 500 {object} HTTPError "Internal server error"
// @Router /cats/{id} [delete]
func (h *CatHandler) DeleteCat(c *gin.Context) {
	id := c.Param("id")
	err := h.service.DeleteCat(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, HTTPError{Message: "Failed to delete cat"})
		return
	}
	c.Status(http.StatusNoContent)
}
