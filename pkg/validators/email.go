package validators

import (
	"github.com/go-playground/validator/v10"

	"github.com/omkarkumbhar47/ledgerly/pkg/utils"
)

// ValidEmail returns whether the given email is valid
func ValidEmail(fl validator.FieldLevel) bool {
	if value, ok := fl.Field().Interface().(string); ok {
		if utils.IsValidEmail(value) {
			return true
		}
	}

	return false
}
