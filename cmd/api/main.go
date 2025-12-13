package main

import (
	"log"
	"net/http"
	"os"

	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/Nappiz/flash-engine/internal/handlers"
	"github.com/Nappiz/flash-engine/internal/middleware"
	"github.com/Nappiz/flash-engine/internal/repository"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: Tidak menemukan file .env, menggunakan environment system")
	}

	dbSource := os.Getenv("DB_SOURCE")
	if dbSource == "" {
		log.Fatal("DB_SOURCE tidak ditemukan di .env!")
	}
	repository.InitDB(dbSource)
	repository.InitRedis()

	ginMode := os.Getenv("GIN_MODE")
	gin.SetMode(ginMode)

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/ping", func(c *gin.Context) {
		err := repository.GetDB().Ping()

		status := "Database Connected"
		if err != nil {
			status = "Database Error: " + err.Error()
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
			"status":  status,
		})
	})

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.GET("/products", handlers.GetAllProducts)
	r.GET("/products/:id", handlers.GetProductById)
	r.GET("/logs", handlers.GetLogs)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/purchase", handlers.PurchaseProduct)
		r.POST("/sync", handlers.SyncStock)
		protected.POST("/products", handlers.CreateProduct)
		protected.PATCH("/products/:id", handlers.UpdateProductStock)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Println("Server running on port " + port)
	r.Run(":" + port)
}
