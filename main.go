package main

import (
	"WEBAPP/config"
	"WEBAPP/handlers"
	"WEBAPP/models"
	"WEBAPP/repositories"

	"github.com/gin-gonic/gin"
)

func main() {
	// Инициализация БД
	db := config.InitDB()

	// Автомиграция. Убедитесь, что это нужно в продакшене!
	db.AutoMigrate(&models.User{})

	// Инициализация репозитория и обработчиков
	userRepo := &repositories.UserRepository{DB: db}
	userHandler := &handlers.UserHandler{Repo: userRepo}

	// Настройка маршрутов
	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.GetUsers)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	router.Run(":8080")
}
