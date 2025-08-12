package main

import (
	"fmt"
	"os"

	"github.com/VikasMeshram2708/go-auth-app/internals/handlers"
	db "github.com/VikasMeshram2708/go-auth-app/internals/utils"
	"github.com/VikasMeshram2708/go-auth-app/internals/utils/db/sync"
	"github.com/VikasMeshram2708/go-auth-app/internals/utils/envcfg"
	"github.com/gin-gonic/gin"
)

// loading env config file
func init() {
	envcfg.LoadEnvCfg()
	db.ConnectToDB()
	sync.SyncDB()
}

func main() {
	fmt.Println("Hello,World!")

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// sign up route
	router.POST("/signup", handlers.SignUP)
	router.POST("/login", handlers.Login)
	router.GET("/validate", handlers.Validate)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	fmt.Println("env", port)
	if err := router.Run(":" + port); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
