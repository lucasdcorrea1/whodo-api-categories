package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, categoryController usecases.CategoryUseCase, h *hub.Hub) {
	RegisterCategoryRoutes(router, categoryController, h)
}
