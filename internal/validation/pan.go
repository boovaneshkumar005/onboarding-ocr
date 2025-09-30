package validation

import "regexp"

func ValidatePAN(p string) bool {
	re := regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`)
	return re.MatchString(p)
}
