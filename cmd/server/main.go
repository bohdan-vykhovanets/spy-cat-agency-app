package main

import (
	"errors"
	"log"
	"net/http"
	"strings"

	_ "github.com/bohdan-vykhovanets/spy-cat-agency-app/docs"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/database"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/handlers"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/repository"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Spy Cat Agency API
// @version 1.0
// @description This is the API for managing the Spy Cat Agency.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @schemes http
func main() {
	if err := setupConfig(); err != nil {
		log.Fatalf("config setup failed: %v", err)
	}

	db, err := database.NewConnection()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	catRepo := repository.NewCatRepository(db)
	catSvc := service.NewCatService(catRepo)
	catHandler := handler.NewCatHandler(catSvc)

	missionRepo := repository.NewMissionRepository(db)
	missionSvc := service.NewMissionService(db, missionRepo)
	missionHandler := handler.NewMissionHandler(missionSvc)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	catHandler.RegisterCatRoutes(api)
	missionHandler.RegisterMissionRoutes(api)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	log.Println("Swagger UI available at http://localhost:8080/swagger/index.html")

	serverPort := viper.GetString("server.port")
	log.Printf("Server starting on port %s", serverPort)
	if err := router.Run(":" + serverPort); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

func setupConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			return err
		}
	}
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	return nil
}
