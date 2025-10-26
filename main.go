package main

import (
	config "go_basic/config"
	"go_basic/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// router := gin.Default()                 // Initializes Gin with default middleware (logger + recovery)
	// db.ConnectDB()      
	router := gin.Default()
	config.ConnectDB() // use the alias here                // Connects to the PostgreSQL DB using GORM
	config.InitJWT();
	routes.RegisterUserRoutes(router)       // Registers your user-related routes
	routes.HealthCheckRoutes(router);      // Registers your user-related routes
	router.Run(":8080")                     // Runs the server on port 8080
}
