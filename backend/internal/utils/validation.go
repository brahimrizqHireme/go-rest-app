package utils

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/iancoleman/strcase"
)

func WriteValidationError(w http.ResponseWriter, err error) {
	validationErrors := make(map[string]string)

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			field := strcase.ToSnake(fe.Field())
			validationErrors[field] = formatValidationMessage(field, fe)
		}
	} else {
		validationErrors["error"] = err.Error()
	}

	response := APIError{
		Message: "validation error",
		Code:    http.StatusUnprocessableEntity,
		Errors:  validationErrors,
	}

	JSON(w, http.StatusUnprocessableEntity, response)
}

func formatValidationMessage(field string, fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return field + " is required"
	case "min":
		return field + " must be at least " + fe.Param() + " characters"
	case "max":
		return field + " must be at most " + fe.Param() + " characters"
	case "gt":
		return field + " must be greater than " + fe.Param()
	case "gte":
		return field + " must be greater than or equal to " + fe.Param()
	case "lt":
		return field + " must be less than " + fe.Param()
	case "lte":
		return field + " must be less than or equal to " + fe.Param()
	case "email":
		return field + " must be a valid email address"
	case "url":
		return field + " must be a valid URL"
	case "oneof":
		return field + " must be one of: " + fe.Param()
	default:
		return field + " is invalid"
	}
}
