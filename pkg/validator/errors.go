package validator

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ValidationError represents a single field validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Tag     string `json:"tag,omitempty"`
	Value   string `json:"value,omitempty"`
}

// ValidationErrors represents a collection of validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

// Error implements the error interface
func (ve ValidationErrors) Error() string {
	if len(ve.Errors) == 0 {
		return "validation failed"
	}

	var messages []string
	for _, e := range ve.Errors {
		messages = append(messages, e.Message)
	}
	return strings.Join(messages, "; ")
}

// FirstError returns the first error message
func (ve ValidationErrors) FirstError() string {
	if len(ve.Errors) == 0 {
		return "validation failed"
	}
	return ve.Errors[0].Message
}

// HasErrors returns true if there are validation errors
func (ve ValidationErrors) HasErrors() bool {
	return len(ve.Errors) > 0
}

// FieldErrors returns a map of field names to error messages
func (ve ValidationErrors) FieldErrors() map[string]string {
	result := make(map[string]string)
	for _, e := range ve.Errors {
		if _, exists := result[e.Field]; !exists {
			result[e.Field] = e.Message
		}
	}
	return result
}

// TranslateErrors converts validator.ValidationErrors to user-friendly ValidationErrors
func TranslateErrors(err error) ValidationErrors {
	var validationErrors ValidationErrors

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		trans := GetTranslator()
		for _, fe := range ve {
			var msg string
			if trans != nil {
				msg = fe.Translate(trans)
			} else {
				msg = getDefaultMessage(fe)
			}

			validationErrors.Errors = append(validationErrors.Errors, ValidationError{
				Field:   fe.Field(),
				Message: msg,
				Tag:     fe.Tag(),
			})
		}
	} else {
		// Handle non-validation errors (e.g., JSON parsing errors)
		validationErrors.Errors = append(validationErrors.Errors, ValidationError{
			Field:   "body",
			Message: sanitizeErrorMessage(err.Error()),
		})
	}

	return validationErrors
}

// getDefaultMessage returns a default message for a validation error
func getDefaultMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + " is required"
	case "email":
		return fe.Field() + " must be a valid email address"
	case "min":
		return fe.Field() + " must be at least " + fe.Param() + " characters"
	case "max":
		return fe.Field() + " must not exceed " + fe.Param() + " characters"
	case "gte":
		return fe.Field() + " must be greater than or equal to " + fe.Param()
	case "lte":
		return fe.Field() + " must be less than or equal to " + fe.Param()
	case "gt":
		return fe.Field() + " must be greater than " + fe.Param()
	case "lt":
		return fe.Field() + " must be less than " + fe.Param()
	case "url":
		return fe.Field() + " must be a valid URL"
	case "uuid":
		return fe.Field() + " must be a valid UUID"
	case "oneof":
		return fe.Field() + " must be one of: " + fe.Param()
	case "password":
		return fe.Field() + " must contain at least 8 characters with uppercase, lowercase, number and special character"
	case "password_medium":
		return fe.Field() + " must contain at least 8 characters with uppercase and lowercase letters"
	case "phone":
		return fe.Field() + " must be a valid phone number"
	case "phone_vn":
		return fe.Field() + " must be a valid Vietnamese phone number"
	case "username":
		return fe.Field() + " must be 3-30 characters and contain only letters, numbers, underscores or hyphens"
	default:
		return fe.Field() + " failed validation: " + fe.Tag()
	}
}

// sanitizeErrorMessage removes potentially sensitive information from error messages
func sanitizeErrorMessage(msg string) string {
	// Remove JSON unmarshalling details that might expose internal structure
	if strings.Contains(msg, "json:") {
		if strings.Contains(msg, "cannot unmarshal") {
			return "invalid request format"
		}
		if strings.Contains(msg, "unexpected end of JSON") {
			return "invalid JSON format"
		}
	}

	// Check for common parsing errors
	if strings.Contains(msg, "invalid character") {
		return "invalid JSON format"
	}

	if strings.Contains(msg, "EOF") {
		return "request body is empty"
	}

	// Return a generic message for unknown errors
	if len(msg) > 100 {
		return "invalid request format"
	}

	return msg
}

// ValidateStruct validates a struct and returns ValidationErrors
func ValidateStruct(s interface{}) ValidationErrors {
	v := GetValidator()
	if v == nil {
		return ValidationErrors{}
	}

	if err := v.Struct(s); err != nil {
		return TranslateErrors(err)
	}

	return ValidationErrors{}
}
