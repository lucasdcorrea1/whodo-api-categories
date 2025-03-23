package v1

import (
	"GoModuleCategories/internal/application/usecases"
	"GoModuleCategories/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, categoryController usecases.CategoryUseCase, h *hub.Hub) {
	RegisterCategoryRoutes(router, categoryController, h)
}
