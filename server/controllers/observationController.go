package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/maisarasherif/hse_observations/server/db/generated"
	"github.com/maisarasherif/hse_observations/server/dto"
	"github.com/maisarasherif/hse_observations/server/logger"
	"github.com/maisarasherif/hse_observations/server/utils"
)

var validate = validator.New()

const defaultPrefix = "PMS-OBS"

// SubmitObservation handles POST /api/observations
func SubmitObservation(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input dto.SubmitObservationInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		if err := validate.Struct(input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "validation failed", "details": err.Error()})
			return
		}

		obsDate, err := time.Parse("2006-01-02", input.ObservationDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid observation_date, expected YYYY-MM-DD"})
			return
		}

		var closingDate pgtype.Date
		if input.ClosingDate != "" {
			cd, err := time.Parse("2006-01-02", input.ClosingDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid closing_date, expected YYYY-MM-DD"})
				return
			}
			closingDate = pgtype.Date{Time: cd, Valid: true}
		}

		categoriesJSON, err := json.Marshal(input.Categories)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode categories"})
			return
		}

		prefix := defaultPrefix
		if input.Prefix != "" {
			prefix = input.Prefix
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		obs, err := db.New(pool).CreateObservationWithSerial(ctx, db.CreateObservationWithSerialParams{
			Prefix:                 prefix,
			ObservationDate:        obsDate,
			Location:               strings.TrimSpace(input.Location),
			ObserverName:           strings.TrimSpace(input.ObserverName),
			ObserverPosition:       strings.TrimSpace(input.ObserverPosition),
			Description:            strings.TrimSpace(input.Description),
			CorrectiveActions:      strings.TrimSpace(input.CorrectiveActions),
			Responsible:            strings.TrimSpace(input.Responsible),
			ClosingDate:            closingDate,
			CorrectiveActionStatus: input.CorrectiveActionStatus,
			HseObservationType:     input.HseObservationType,
			Status:                 "OPEN",
			Categories:             categoriesJSON,
			AdditionalComments:     strings.TrimSpace(input.AdditionalComments),
			SubmittedBy:            strings.TrimSpace(input.SubmittedBy),
		})
		if err != nil {
			logger.Log.Error().Err(err).Msg("failed to create observation")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to submit observation"})
			return
		}

		logger.Log.Info().
			Str("serial", obs.SerialNumber.String).
			Str("observer", obs.ObserverName).
			Str("hse_type", obs.HseObservationType).
			Msg("observation submitted")

		c.JSON(http.StatusCreated, toResponse(obs))
	}
}

// GetObservations handles GET /api/observations
func GetObservations(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		limit, offset, query := utils.ParsePagination(c)
		queries := db.New(pool)

		statusFilter := c.Query("status")
		hseTypeFilter := c.Query("hse_type")

		var (
			observations []db.Observation
			total        int64
			err          error
		)

		switch {
		case statusFilter != "":
			observations, err = queries.GetObservationsByStatus(ctx, db.GetObservationsByStatusParams{
				Status: statusFilter,
				Limit:  limit,
				Offset: offset,
			})
			if err == nil {
				total, err = queries.CountObservationsByStatus(ctx, statusFilter)
			}
		case hseTypeFilter != "":
			observations, err = queries.GetObservationsByHSEType(ctx, db.GetObservationsByHSETypeParams{
				HseObservationType: hseTypeFilter,
				Limit:              limit,
				Offset:             offset,
			})
			if err == nil {
				total, err = queries.CountObservationsByHSEType(ctx, hseTypeFilter)
			}
		default:
			observations, err = queries.GetAllObservationsPaginated(ctx, db.GetAllObservationsPaginatedParams{
				Limit:  limit,
				Offset: offset,
			})
			if err == nil {
				total, err = queries.CountObservations(ctx)
			}
		}

		if err != nil {
			logger.Log.Error().Err(err).Msg("failed to fetch observations")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch observations"})
			return
		}

		responses := make([]dto.ObservationResponse, len(observations))
		for i, o := range observations {
			responses[i] = toResponse(o)
		}

		c.JSON(http.StatusOK, dto.PaginatedResponse{
			Data: responses,
			Meta: utils.BuildMeta(query, total),
		})
	}
}

// GetObservation handles GET /api/observations/:serial
func GetObservation(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		serial := c.Param("serial")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		obs, err := db.New(pool).GetObservationBySerial(ctx, pgtype.Text{String: serial, Valid: true})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "observation not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch observation"})
			return
		}

		c.JSON(http.StatusOK, toResponse(obs))
	}
}

// UpdateObservationStatus handles PATCH /api/observations/:serial/status
func UpdateObservationStatus(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		serial := c.Param("serial")

		var input dto.UpdateObservationStatusInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		if err := validate.Struct(input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "validation failed", "details": err.Error()})
			return
		}

		var closingDate pgtype.Date
		if input.ClosingDate != "" {
			cd, err := time.Parse("2006-01-02", input.ClosingDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid closing_date, expected YYYY-MM-DD"})
				return
			}
			closingDate = pgtype.Date{Time: cd, Valid: true}
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		queries := db.New(pool)

		// Confirm it exists first
		existing, err := queries.GetObservationBySerial(ctx, pgtype.Text{String: serial, Valid: true})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "observation not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch observation"})
			return
		}

		rows, err := queries.UpdateObservationStatus(ctx, db.UpdateObservationStatusParams{
			Status:                 input.Status,
			CorrectiveActionStatus: input.CorrectiveActionStatus,
			ClosingDate:            closingDate,
			SerialNumber:           pgtype.Text{String: serial, Valid: true},
		})
		if err != nil || rows == 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update observation"})
			return
		}

		logger.Log.Info().
			Str("serial", serial).
			Str("old_status", existing.Status).
			Str("new_status", input.Status).
			Msg("observation status updated")

		c.JSON(http.StatusOK, gin.H{"message": "observation updated successfully"})
	}
}

// toResponse maps db.Observation → dto.ObservationResponse
func toResponse(o db.Observation) dto.ObservationResponse {
	var categories []string
	if len(o.Categories) > 0 {
		_ = json.Unmarshal(o.Categories, &categories)
	}
	if categories == nil {
		categories = []string{}
	}

	resp := dto.ObservationResponse{
		ID:                     o.ID,
		SerialNumber:           o.SerialNumber.String,
		ObservationDate:        o.ObservationDate.Format("2006-01-02"),
		Location:               o.Location,
		ObserverName:           o.ObserverName,
		ObserverPosition:       o.ObserverPosition,
		Description:            o.Description,
		CorrectiveActions:      o.CorrectiveActions,
		Responsible:            o.Responsible,
		CorrectiveActionStatus: o.CorrectiveActionStatus,
		HseObservationType:     o.HseObservationType,
		Status:                 o.Status,
		Categories:             categories,
		AdditionalComments:     o.AdditionalComments,
		SubmittedBy:            o.SubmittedBy,
		SubmittedAt:            o.SubmittedAt,
	}

	if o.ClosingDate.Valid {
		s := o.ClosingDate.Time.Format("2006-01-02")
		resp.ClosingDate = &s
	}

	return resp
}
