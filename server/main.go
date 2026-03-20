package main

import (
	"github.com/gin-gonic/gin"
	"github.com/maisarasherif/hse_observations/server/controllers"
	"github.com/maisarasherif/hse_observations/server/database"
	"github.com/maisarasherif/hse_observations/server/logger"
	"github.com/maisarasherif/hse_observations/server/middleware"
	"github.com/maisarasherif/hse_observations/server/routes"
)

func main() {
	logger.Init()

	pool := database.Connect()
	defer pool.Close()

	controllers.SeedAdminUser(pool)

	router := gin.New()
	router.Use(
		middleware.CORSMiddleware(),
		middleware.RequestIDMiddleware(),
		middleware.LoggerMiddleware(),
		gin.Recovery(),
	)

	router.SetTrustedProxies(nil)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	routes.SetupRoutes(router, pool)

	logger.Log.Info().Str("port", "8080").Msg("PMS HSE server starting")
	if err := router.Run(":8080"); err != nil {
		logger.Log.Fatal().Err(err).Msg("server failed to start")
	}
}
