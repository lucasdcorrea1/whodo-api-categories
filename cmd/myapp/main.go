package main

import (
	"log"
	"net/http"

	"GoModuleCategories/internal/app"
	"GoModuleCategories/internal/application/usecases"
	"GoModuleCategories/internal/interfaces/http/handlers/websocket/hub"
	"GoModuleCategories/internal/persistence/database"
	"GoModuleCategories/internal/persistence/repositories"
	v1 "GoModuleCategories/internal/presentation/controllers/v1"

	_ "GoModuleCategories/docs" // Documentação gerada pelo swag

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Carrega as variáveis de ambiente e inicializa o banco de dados
	app.LoadEnv()
	database.InitDB()

	// Cria o router do Gin e configura os middlewares
	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	hubInstance := hub.NewHub()
	go hubInstance.Run()

	// Cria a implementação do repositório e use case para Order
	categoryRepo := repositories.NewCategoryRepository()
	categoryUseCase := usecases.NewCategoryUsecase(categoryRepo)
	v1.RegisterCategoryRoutes(r, categoryUseCase, hubInstance)

	log.Println("API is running on port 8040")
	if err := r.Run(":8040"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
