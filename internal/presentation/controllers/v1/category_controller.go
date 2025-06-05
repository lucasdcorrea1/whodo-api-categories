package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/interfaces/http/handlers"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

func RegisterCategoryRoutes(router *gin.Engine, categoryUseCase usecases.CategoryUseCase, h *hub.Hub) {
	handler := handlers.NewCategoryHandler(categoryUseCase, h)

	api := router.Group("/api/v1")
	{
		api.POST("/category", handler.CreateCategory)
		api.PUT("/category/:id", handler.UpdateCategory)
		api.DELETE("/category/:id", handler.DeleteCategory)
		api.GET("/category/:id", handler.GetCategory)
		api.GET("/category", handler.ListCategories)
	}
}
