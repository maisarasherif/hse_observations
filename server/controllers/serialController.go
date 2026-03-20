package controllers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GetCurrentSerial handles GET /api/serial/current
// Returns a preview of what the next serial will look like WITHOUT incrementing.
func GetCurrentSerial(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		prefix := c.DefaultQuery("prefix", defaultPrefix)
		year := time.Now().Year()

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var current int32
		err := pool.QueryRow(ctx,
			`SELECT counter FROM serial_counters WHERE prefix = $1 AND year = $2`,
			prefix, year,
		).Scan(&current)

		next := current + 1
		if err != nil {
			next = 1 // no row yet → first of the year
		}

		preview := fmt.Sprintf("%s-%d-%04d", prefix, year, next)

		c.JSON(http.StatusOK, gin.H{
			"preview": preview,
			"note":    "confirmed only on submission",
		})
	}
}
