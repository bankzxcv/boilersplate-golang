package validator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator wraps the go-playground validator
type Validator struct {
	validate *validator.Validate
}

// ValidationError represents a single validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors represents a collection of validation errors
type ValidationErrors struct {
	Error   string            `json:"error"`
	Details []ValidationError `json:"details"`
}

// New creates a new Validator instance with custom validators registered
func New() *Validator {
	v := validator.New()

	// Register custom validators
	v.RegisterValidation("article_status", validateArticleStatus)
	v.RegisterValidation("item_status", validateItemStatus)
	v.RegisterValidation("alpha_spaces", validateAlphaSpaces)
	v.RegisterValidation("url_optional", validateURLOptional)

	return &Validator{validate: v}
}

// ValidateStruct validates a struct and returns formatted errors
func (v *Validator) ValidateStruct(s interface{}) error {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	// Format validation errors
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return err
	}

	return v.FormatValidationErrors(validationErrors)
}

// FormatValidationErrors converts validator errors to a user-friendly format
func (v *Validator) FormatValidationErrors(errs validator.ValidationErrors) error {
	var details []ValidationError

	for _, err := range errs {
		details = append(details, ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: v.getErrorMessage(err),
		})
	}

	return &ValidationErrors{
		Error:   "Validation failed",
		Details: details,
	}
}

// getErrorMessage returns a user-friendly error message for a validation error
func (v *Validator) getErrorMessage(err validator.FieldError) string {
	field := err.Field()
	tag := err.Tag()
	param := err.Param()

	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		if err.Type().String() == "string" {
			return fmt.Sprintf("%s must be at least %s characters long", field, param)
		}
		return fmt.Sprintf("%s must be at least %s", field, param)
	case "max":
		if err.Type().String() == "string" {
			return fmt.Sprintf("%s must be less than %s characters", field, param)
		}
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, strings.ReplaceAll(param, " ", ", "))
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "article_status":
		return fmt.Sprintf("%s must be one of: draft, published, archived", field)
	case "item_status":
		return fmt.Sprintf("%s must be one of: active, inactive, discontinued", field)
	case "alpha_spaces":
		return fmt.Sprintf("%s can only contain letters and spaces", field)
	case "url_optional":
		return fmt.Sprintf("%s must be a valid URL if provided", field)
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", field, param)
	case "numeric":
		return fmt.Sprintf("%s must be numeric", field)
	case "alphanum":
		return fmt.Sprintf("%s must be alphanumeric", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// Error implements the error interface for ValidationErrors
func (ve *ValidationErrors) Error() string {
	if len(ve.Details) == 0 {
		return ve.Error
	}

	var messages []string
	for _, detail := range ve.Details {
		messages = append(messages, fmt.Sprintf("%s: %s", detail.Field, detail.Message))
	}
	return fmt.Sprintf("%s: %s", ve.Error, strings.Join(messages, "; "))
}

// Custom validation functions

// validateArticleStatus validates article status values
func validateArticleStatus(fl validator.FieldLevel) bool {
	status := fl.Field().String()
	validStatuses := []string{"draft", "published", "archived"}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// validateItemStatus validates item status values
func validateItemStatus(fl validator.FieldLevel) bool {
	status := fl.Field().String()
	validStatuses := []string{"active", "inactive", "discontinued"}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// validateAlphaSpaces validates that field contains only alphabetic characters and spaces
func validateAlphaSpaces(fl validator.FieldLevel) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z\s]+$`, fl.Field().String())
	return matched
}

// validateURLOptional validates URL only if it's not empty
func validateURLOptional(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	if value == "" {
		return true
	}

	urlRegex := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	return urlRegex.MatchString(value)
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// ValidateURL validates URL format
func ValidateURL(url string) bool {
	urlRegex := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	return urlRegex.MatchString(url)
}

// ValidatePhoneNumber validates phone number format (basic international format)
func ValidatePhoneNumber(phone string) bool {
	phoneRegex := regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
	return phoneRegex.MatchString(phone)
}

// ValidatePasswordStrength validates password strength
// Requires at least 8 characters, one uppercase, one lowercase, one number
func ValidatePasswordStrength(password string) (bool, string) {
	if len(password) < 8 {
		return false, "Password must be at least 8 characters long"
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)

	if !hasUpper {
		return false, "Password must contain at least one uppercase letter"
	}
	if !hasLower {
		return false, "Password must contain at least one lowercase letter"
	}
	if !hasNumber {
		return false, "Password must contain at least one number"
	}

	return true, ""
}

// SanitizeString removes potentially harmful characters from input
func SanitizeString(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	// Trim whitespace
	input = strings.TrimSpace(input)

	return input
}
