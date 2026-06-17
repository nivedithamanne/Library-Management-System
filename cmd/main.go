package main

import (
	"library-backend/internal/config"
	"library-backend/internal/handlers"
	"library-backend/internal/middleware"
	"log"

	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	config.InitDB()

	r := gin.Default()

	r.POST("/register", handlers.RegisterUser)
	r.POST("/login", handlers.Login)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())

	auth.POST("/books", handlers.CreateBook)
	auth.GET("/books", handlers.GetBooks)
	auth.POST("/issue", handlers.IssueBook)
	auth.POST("/return", handlers.ReturnBook)

	r.Run(":8080")
}
