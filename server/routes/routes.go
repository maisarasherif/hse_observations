package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maisarasherif/hse_observations/server/controllers"
	"github.com/maisarasherif/hse_observations/server/middleware"
)

func SetupRoutes(router *gin.Engine, pool *pgxpool.Pool) {
	api := router.Group("/api")

	// ── Public ────────────────────────────────────────────────────────────────
	api.POST("/auth/login", controllers.Login(pool))

	// ── Protected (JWT required) ──────────────────────────────────────────────
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.GET("/serial/current", controllers.GetCurrentSerial(pool))

	protected.POST("/observations", controllers.SubmitObservation(pool))
	protected.GET("/observations", controllers.GetObservations(pool))
	protected.GET("/observations/:serial", controllers.GetObservation(pool))
	protected.PATCH("/observations/:serial/status", controllers.UpdateObservationStatus(pool))
}
