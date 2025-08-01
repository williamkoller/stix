package shared

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

func GenerateUUID() string {
	return uuid.New().String()
}

func GenerateSlug(name string) string {
	re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	slug := re.ReplaceAllString(name, "-")
	slug = regexp.MustCompile(`-+`).ReplaceAllString(slug, "-")
	slug = regexp.MustCompile(`(^-|-$)`).ReplaceAllString(slug, "")
	return strings.ToLower(slug)
}
