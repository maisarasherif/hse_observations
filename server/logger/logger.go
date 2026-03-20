package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func Init() {
	zerolog.TimeFieldFormat = time.RFC3339

	env := os.Getenv("APP_ENV")

	if env == "production" {
		Log = zerolog.New(os.Stdout).
			With().
			Timestamp().
			Str("service", "pms-hse-server").
			Logger()
	} else {
		Log = zerolog.New(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "15:04:05",
		}).
			With().
			Timestamp().
			Str("service", "pms-hse-server").
			Logger()
	}
}
