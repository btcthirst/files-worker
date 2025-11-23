package mixer

import (
	"regexp"
	"strings"
)

// parseTableRow splits a table row by delimiter (|, tab, or multiple spaces)
func parseTableRow(line string) []string {
	// Try pipe delimiter first
	if strings.Contains(line, "|") {
		parts := strings.Split(line, "|")
		result := make([]string, 0)
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}

	// Try tab delimiter
	if strings.Contains(line, "\t") {
		parts := strings.Split(line, "\t")
		result := make([]string, 0)
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 1 {
			return result
		}
	}

	// Try multiple spaces (2+)
	re := regexp.MustCompile(`\s{2,}`)
	parts := re.Split(line, -1)
	result := make([]string, 0)
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}

// hasDelimiter checks if line has table delimiters
func hasDelimiter(line string) bool {
	return strings.Contains(line, "|") || regexp.MustCompile(`\s{2,}`).MatchString(line)
}

// isSeparatorLine checks if line is a separator (dashes, equals, etc.)
func isSeparatorLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) == 0 {
		return false
	}

	// Check if line consists mostly of separator characters
	separatorChars := 0
	for _, ch := range trimmed {
		if ch == '-' || ch == '=' || ch == '_' || ch == '│' || ch == ' ' || ch == '\t' {
			separatorChars++
		}
	}

	return float64(separatorChars)/float64(len(trimmed)) > 0.8
}
