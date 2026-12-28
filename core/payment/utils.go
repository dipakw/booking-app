package payment

import "regexp"

var digitsRegex = regexp.MustCompile(`^[0-9]+$`)

func isDigitsString(s string) bool {
	return digitsRegex.MatchString(s)
}
