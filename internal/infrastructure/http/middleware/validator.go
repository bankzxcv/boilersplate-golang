package middleware

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/bankzxcv/streamproject/internal/pkg/validator"
)

// ValidationMiddleware creates a middleware for request validation
func ValidationMiddleware(v *validator.Validator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only validate POST, PUT, PATCH requests
			if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
				// Store the request body for later use
				// This is handled in the individual handlers
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ValidateRequest validates a request body against a given struct
func ValidateRequest(v *validator.Validator, w http.ResponseWriter, r *http.Request, target interface{}) error {
	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return err
	}
	defer r.Body.Close()

	// Parse JSON
	if err := json.Unmarshal(body, target); err != nil {
		RespondWithValidationError(w, "Invalid JSON format", nil)
		return err
	}

	// Validate the struct
	if err := v.ValidateStruct(target); err != nil {
		if valErr, ok := err.(*validator.ValidationErrors); ok {
			RespondWithValidationError(w, valErr.Error, valErr.Details)
			return err
		}
		RespondWithValidationError(w, "Validation failed", nil)
		return err
	}

	return nil
}

// ErrorResponse represents a generic error response
type ErrorResponse struct {
	Error   string                       `json:"error"`
	Details []validator.ValidationError  `json:"details,omitempty"`
}

// RespondWithValidationError sends a validation error response
func RespondWithValidationError(w http.ResponseWriter, message string, details []validator.ValidationError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	response := ErrorResponse{
		Error:   message,
		Details: details,
	}

	json.NewEncoder(w).Encode(response)
}

// RespondWithError sends a generic error response
func RespondWithError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Error: message,
	}

	json.NewEncoder(w).Encode(response)
}

// RespondWithJSON sends a JSON response
func RespondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}
