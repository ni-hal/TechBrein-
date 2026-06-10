package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/yourorg/projectmgmt/docs"
	"github.com/yourorg/projectmgmt/internal/handler"
	"github.com/yourorg/projectmgmt/internal/middleware"
	"github.com/yourorg/projectmgmt/internal/repository"
	"github.com/yourorg/projectmgmt/internal/service"
	"github.com/yourorg/projectmgmt/pkg"
)

// @title           Project Management API
// @version         1.0
// @description     Mini project management system
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @host localhost:8080
// @BasePath /api/v1
func main() {
	_ = godotenv.Load()

	db, err := pkg.NewDB()
	if err != nil {
		log.Fatal("db:", err)
	}

	// Repos
	userRepo := repository.NewUserRepo(db)
	projectRepo := repository.NewProjectRepo(db)
	taskRepo := repository.NewTaskRepo(db)

	// Services
	authSvc := service.NewAuthService(userRepo)
	userSvc := service.NewUserService(userRepo)
	projectSvc := service.NewProjectService(projectRepo)
	taskSvc := service.NewTaskService(taskRepo)

	// Handlers
	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(userSvc)
	projectH := handler.NewProjectHandler(projectSvc)
	taskH := handler.NewTaskHandler(taskSvc)

	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", authH.Login)

		auth := v1.Group("", middleware.Auth())
		{
			// Users — admin only create
			auth.POST("/users", middleware.RequireRole("admin"), userH.Create)
			auth.GET("/users", userH.List)

			// Projects
			auth.POST("/projects", projectH.Create)
			auth.GET("/projects", projectH.List)
			auth.PUT("/projects/:id", projectH.Update)
			auth.DELETE("/projects/:id", middleware.RequireRole("admin"), projectH.Delete)

			// Tasks
			auth.POST("/tasks", taskH.Create)
			auth.GET("/tasks", taskH.List)
			auth.PATCH("/tasks/:id/assign", taskH.Assign)
			auth.PATCH("/tasks/:id/status", taskH.UpdateStatus)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on :%s", port)
	log.Fatal(r.Run(":" + port))
}
