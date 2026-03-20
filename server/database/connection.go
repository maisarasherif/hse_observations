package database

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/maisarasherif/hse_observations/server/logger"
)

func Connect() *pgxpool.Pool {
	if err := godotenv.Load(".env"); err != nil {
		logger.Log.Warn().Msg("no .env file found, falling back to environment variables")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Log.Fatal().Msg("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to connect to PostgreSQL")
	}

	if err := pool.Ping(context.Background()); err != nil {
		logger.Log.Fatal().Err(err).Msg("database ping failed")
	}

	logger.Log.Info().Msg("connected to PostgreSQL")
	return pool
}
