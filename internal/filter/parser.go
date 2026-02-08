package filter

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

// Regex pour capturer la clé, l'opérateur et la valeur
// Supporte: key:value, key=value, key>value, key<=value, etc.
var filterRegex = regexp.MustCompile(`^([a-zA-Z0-9_-]+)\s*(:|>=|<=|>|<|=)\s*(.+)$`)

// Parse convertit une chaîne de caractères (ex: "state:open,created>7d") en slice de filtres
func Parse(filterStr string) ([]types.Filter, error) {
	if strings.TrimSpace(filterStr) == "" {
		return []types.Filter{}, nil
	}

	var filters []types.Filter
	// Split par virgule pour gérer plusieurs filtres
	parts := strings.Split(filterStr, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		filter, err := parseSingleFilter(part)
		if err != nil {
			return nil, err
		}

		filters = append(filters, filter)
	}

	return filters, nil
}

func parseSingleFilter(filterStr string) (types.Filter, error) {
	matches := filterRegex.FindStringSubmatch(filterStr)
	if len(matches) != 4 {
		// Fallback pour le format simple "key" (ex: "draft" pour draft:true)
		return types.Filter{}, fmt.Errorf("invalid filter format: '%s' (expected key:value or key=value)", filterStr)
	}

	key := strings.ToLower(matches[1])
	operator := matches[2]
	value := strings.Trim(matches[3], `"' `) // Supprime les quotes si présentes

	// Normalisation de l'opérateur ':' en '='
	if operator == ":" {
		operator = "="
	}

	// Validation des clés autorisées et de leurs types
	if err := validateFilter(key, value, operator); err != nil {
		return types.Filter{}, err
	}

	return types.Filter{
		Key:      key,
		Operator: operator,
		Value:    value,
	}, nil
}

// validateFilter vérifie que la clé est connue et que la valeur est cohérente
func validateFilter(key, value, operator string) error {
	validKeys := map[string]string{
		"state":     "string",
		"author":    "string",
		"label":     "string",
		"base":      "string",
		"head":      "string",
		"assignee":  "string",
		"reviewer":  "string",
		"milestone": "string",
		"created":   "date",
		"updated":   "date",
		"comments":  "int",
		"draft":     "bool",
		"merged":    "bool",
	}

	dataType, exists := validKeys[key]
	if !exists {
		return fmt.Errorf("unknown filter key: '%s'", key)
	}

	// Validation spécifique par type
	switch dataType {
	case "int":
		if _, err := strconv.Atoi(value); err != nil {
			return fmt.Errorf("key '%s' requires a numeric value, got '%s'", key, value)
		}
	case "bool":
		val := strings.ToLower(value)
		if val != "true" && val != "false" {
			return fmt.Errorf("key '%s' requires a boolean value (true/false), got '%s'", key, value)
		}
	case "date":
		if _, err := ParseDate(value); err != nil {
			return err
		}
	}

	return nil
}

// ParseDate convertit les formats relatifs (7d, 2h) ou absolus en time.Time
func ParseDate(value string) (time.Time, error) {
	value = strings.ToLower(value)

	// Dates relatives
	if strings.HasSuffix(value, "d") {
		days, err := strconv.Atoi(strings.TrimSuffix(value, "d"))
		if err == nil {
			return time.Now().AddDate(0, 0, -days), nil
		}
	}
	if strings.HasSuffix(value, "h") {
		hours, err := strconv.Atoi(strings.TrimSuffix(value, "h"))
		if err == nil {
			return time.Now().Add(-time.Duration(hours) * time.Hour), nil
		}
	}
	if strings.HasSuffix(value, "m") {
		months, err := strconv.Atoi(strings.TrimSuffix(value, "m"))
		if err == nil {
			return time.Now().AddDate(0, -months, 0), nil
		}
	}

	// Dates absolues
	layouts := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid date format '%s' (use '7d', '24h' or 'YYYY-MM-DD')", value)
}