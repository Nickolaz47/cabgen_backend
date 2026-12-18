package utils

import (
	"regexp"
	"strings"
)

var (
	unsafeFilenameChars = regexp.MustCompile(`[^A-Za-z0-9.-]+`)
	underscoreBeforeDot = regexp.MustCompile(`_\.`)
)

func SanitizeFilename(name string) string {
	cleaned := unsafeFilenameChars.ReplaceAllString(strings.TrimSpace(name), "_")
	cleaned = underscoreBeforeDot.ReplaceAllString(cleaned, ".")
	return strings.Trim(cleaned, "_")
}
