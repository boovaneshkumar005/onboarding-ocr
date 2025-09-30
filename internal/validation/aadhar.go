package validation

import (
	"strings"
)

func ValidateAadhaar(a string) bool {
	digits := strings.ReplaceAll(a, " ", "")
	if len(digits) != 12 {
		return false
	}
	return true
}
