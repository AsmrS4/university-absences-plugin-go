package utils

import (
	"regexp"
	"strings"
)

var fioRegex = regexp.MustCompile(`^[\p{L}][\p{L}\s'\-\.]*[\p{L}\.]$`)

func ValidateFIO(fio string) bool {
	trimmed := strings.TrimSpace(fio)
	return len(trimmed) >= 2 && len(trimmed) <= 150 && fioRegex.MatchString(trimmed)
}
