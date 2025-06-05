package handlers

import (
	// "GoModuleCommon/domain/models"
	"encoding/json"
	"net/http"
	"strconv"

	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/infra/services/websocketservice"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	categoryUseCase usecases.CategoryUseCase
	hub             *hub.Hub
}

func NewCategoryHandler(categoryUseCase usecases.CategoryUseCase, h *hub.Hub) *CategoryHandler {
	return &CategoryHandler{
		categoryUseCase: categoryUseCase,
		hub:             h,
	}
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var customer models.Category
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.categoryUseCase.CreateCategory(&customer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "customer created successfully", "customer": customer})
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	var customer models.Category
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	customer.ID = id

	if err := h.categoryUseCase.UpdateCategory(&customer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	wsService := websocketservice.NewWebSocketService(h.hub)
	if customerData, err := json.Marshal(customer); err == nil {
		wsService.Publish("customer", "updated", customerData)
	}

	c.JSON(http.StatusOK, gin.H{"message": "customer updated successfully", "customer": customer})
}

// Deletecustomer remove um pedido pelo ID.
func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	if err := h.categoryUseCase.DeleteCategory(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "customer deleted successfully"})
}

func (h *CategoryHandler) GetCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	customer, err := h.categoryUseCase.FindCategoryByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if customer == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
		return
	}
	c.JSON(http.StatusOK, customer)
}

func (h *CategoryHandler) ListCategories(c *gin.Context) {
	customers, err := h.categoryUseCase.ListCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, customers)
}
