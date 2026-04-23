package handler

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

// formatValidationErrors converts validator errors into a readable string.
func formatValidationErrors(err error) string {
	var msgs []string
	for _, e := range err.(validator.ValidationErrors) {
		msgs = append(msgs, e.Field()+": "+e.Tag())
	}
	return strings.Join(msgs, "; ")
}
