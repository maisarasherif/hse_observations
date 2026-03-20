package dto

import "time"

// ==================== Pagination ====================

type PaginationQuery struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type PaginatedResponse struct {
	Data interface{}    `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// ==================== Observation ====================

type SubmitObservationInput struct {
	Prefix                 string   `json:"prefix"                   validate:"omitempty,max=50"`
	ObservationDate        string   `json:"observation_date"         validate:"required"`
	Location               string   `json:"location"                 validate:"required,max=300"`
	ObserverName           string   `json:"observer_name"            validate:"required,max=200"`
	ObserverPosition       string   `json:"observer_position"        validate:"max=200"`
	Description            string   `json:"description"              validate:"required"`
	CorrectiveActions      string   `json:"corrective_actions"       validate:"max=2000"`
	Responsible            string   `json:"responsible"              validate:"max=200"`
	ClosingDate            string   `json:"closing_date"             validate:"omitempty"`
	CorrectiveActionStatus string   `json:"corrective_action_status" validate:"omitempty,oneof=OPEN IN_PROGRESS CLOSED"`
	HseObservationType     string   `json:"hse_observation_type"     validate:"required,oneof=SAFE_ACT UNSAFE_ACT NEAR_MISS UNSAFE_CONDITION IMPROVEMENT_OPPORTUNITY"`
	Categories             []string `json:"categories"`
	AdditionalComments     string   `json:"additional_comments"      validate:"max=2000"`
	SubmittedBy            string   `json:"submitted_by"             validate:"max=200"`
}

type ObservationResponse struct {
	ID                     int64     `json:"id"`
	SerialNumber           string    `json:"serial_number"`
	ObservationDate        string    `json:"observation_date"`
	Location               string    `json:"location"`
	ObserverName           string    `json:"observer_name"`
	ObserverPosition       string    `json:"observer_position"`
	Description            string    `json:"description"`
	CorrectiveActions      string    `json:"corrective_actions"`
	Responsible            string    `json:"responsible"`
	ClosingDate            *string   `json:"closing_date"`
	CorrectiveActionStatus string    `json:"corrective_action_status"`
	HseObservationType     string    `json:"hse_observation_type"`
	Status                 string    `json:"status"`
	Categories             []string  `json:"categories"`
	AdditionalComments     string    `json:"additional_comments"`
	SubmittedBy            string    `json:"submitted_by"`
	SubmittedAt            time.Time `json:"submitted_at"`
}

type UpdateObservationStatusInput struct {
	Status                 string `json:"status"                   validate:"required,oneof=OPEN CLOSED"`
	CorrectiveActionStatus string `json:"corrective_action_status" validate:"required,oneof=OPEN IN_PROGRESS CLOSED"`
	ClosingDate            string `json:"closing_date"             validate:"omitempty"`
}
