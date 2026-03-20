package controllers

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/maisarasherif/hse_observations/server/db/generated"
	"github.com/maisarasherif/hse_observations/server/logger"
	"github.com/maisarasherif/hse_observations/server/utils"
	"golang.org/x/crypto/bcrypt"
)

type LoginInput struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// Login handles POST /api/auth/login
func Login(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input LoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		if err := validate.Struct(input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email or password format"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		user, err := db.New(pool).GetUserByEmail(ctx, input.Email)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
			logger.Log.Warn().Str("email", input.Email).Msg("failed login attempt")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}

		token, err := utils.GenerateToken(user.ID, user.Email, user.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		logger.Log.Info().Str("email", user.Email).Msg("user logged in")

		c.JSON(http.StatusOK, gin.H{
			"token": token,
			"user": gin.H{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
			},
		})
	}
}

// SeedAdminUser creates the first admin user from env vars if no users exist.
func SeedAdminUser(pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	queries := db.New(pool)

	count, err := queries.CountUsers(ctx)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to check users table")
	}
	if count > 0 {
		return
	}

	email := os.Getenv("SEED_ADMIN_EMAIL")
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	name := os.Getenv("SEED_ADMIN_NAME")

	if email == "" || password == "" {
		logger.Log.Fatal().Msg("no users found — set SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD in .env")
	}
	if name == "" {
		name = "Admin"
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to hash admin password")
	}

	_, err = queries.CreateUser(ctx, db.CreateUserParams{
		Email:    email,
		Password: string(hashed),
		Name:     name,
	})
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to seed admin user")
	}

	logger.Log.Info().Str("email", email).Msg("admin user created")
}
