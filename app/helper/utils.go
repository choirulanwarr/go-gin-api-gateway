package helper

import (
	"regexp"
	"strings"
)

func toSnakeCaseBuildErrorKey(s string) string {
	snake := regexp.MustCompile("(.)([A-Z][a-z]+)").ReplaceAllString(s, "${1}_${2}")
	snake = regexp.MustCompile("([a-z0-9])([A-Z])").ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}

func ValidationBuildErrorFormattedKey(namespace string) string {
	parts := strings.Split(namespace, ".")
	if len(parts) <= 1 {
		return ""
	}

	var result strings.Builder
	result.Grow(len(namespace))
	fieldParts := parts[1:]
	for i, part := range fieldParts {
		if i > 0 {
			result.WriteRune('.')
		}
		if matches := regexp.MustCompile(`^(\w+)\[(\d+)\]$`).FindStringSubmatch(part); len(matches) == 3 {
			fieldName := matches[1]
			index := matches[2]
			result.WriteString(toSnakeCaseBuildErrorKey(fieldName))
			result.WriteRune('.')
			result.WriteString(index)
		} else {
			result.WriteString(toSnakeCaseBuildErrorKey(part))
		}
	}
	return result.String()
}
