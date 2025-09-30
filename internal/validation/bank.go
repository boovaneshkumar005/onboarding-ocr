package validation

import "regexp"

func ValidateBankAccount(acc, ifsc string) bool {
	if len(acc) < 9 || len(acc) > 18 {
		return false
	}
	re := regexp.MustCompile(`^[A-Z]{4}0[A-Z0-9]{6}$`)
	return re.MatchString(ifsc)
}
