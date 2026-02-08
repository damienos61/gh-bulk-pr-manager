package filter

import (
	"regexp"
	"strings"
	"time"

	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

// Evaluate checks if a PR matches ALL provided filters (AND logic)
func Evaluate(pr types.PullRequest, filters []types.Filter) (bool, error) {
	for _, filter := range filters {
		match, err := evaluateSingle(pr, filter)
		if err != nil {
			return false, err
		}
		if !match {
			return false, nil
		}
	}
	return true, nil
}

func evaluateSingle(pr types.PullRequest, filter types.Filter) (bool, error) {
	// Default operator normalization
	op := filter.Operator
	if op == ":" || op == "" {
		op = "="
	}

	switch filter.Key {
	case "state":
		return compareString(pr.State, filter.Value, op), nil
	case "author":
		return compareString(pr.Author, filter.Value, op), nil
	case "label":
		// FIX: Convert []types.Label to []string for evaluateListMatch
		var labelNames []string
		for _, l := range pr.Labels {
			labelNames = append(labelNames, l.Name)
		}
		return evaluateListMatch(labelNames, filter.Value, op), nil
	case "assignee":
		return evaluateListMatch(pr.Assignees, filter.Value, op), nil
	case "base":
		return compareString(pr.BaseRef, filter.Value, op), nil
	case "head":
		return compareString(pr.HeadRef, filter.Value, op), nil
	case "created":
		return evaluateDate(pr.CreatedAt, filter.Value, op)
	case "updated":
		return evaluateDate(pr.UpdatedAt, filter.Value, op)
	case "draft":
		return evaluateBool(pr.Draft, filter.Value, op), nil
	case "merged":
		return evaluateBool(pr.Merged, filter.Value, op), nil
	default:
		return false, nil
	}
}

// compareString handles text comparisons and Regex support
func compareString(actual, expected, operator string) bool {
	if operator == "!=" {
		return !compareString(actual, expected, "=")
	}

	if strings.ContainsAny(expected, ".*+^$[]") {
		re, err := regexp.Compile("(?i)" + expected)
		if err == nil {
			return re.MatchString(actual)
		}
	}

	actual = strings.ToLower(actual)
	expected = strings.ToLower(expected)

	switch operator {
	case "=":
		return actual == expected
	case ">":
		return actual > expected
	case "<":
		return actual < expected
	default:
		return false
	}
}

// evaluateListMatch checks if a value is present in a list (Labels, Assignees)
func evaluateListMatch(items []string, pattern, operator string) bool {
	isNegation := operator == "!="
	matchFound := false

	var re *regexp.Regexp
	if strings.ContainsAny(pattern, ".*+^$[]") {
		re, _ = regexp.Compile("(?i)" + pattern)
	}

	for _, item := range items {
		if re != nil {
			if re.MatchString(item) {
				matchFound = true
				break
			}
		} else if strings.EqualFold(item, pattern) {
			matchFound = true
			break
		}
	}

	if isNegation {
		return !matchFound
	}
	return matchFound
}

// evaluateDate compares timestamps
func evaluateDate(date time.Time, value, operator string) (bool, error) {
	threshold, err := ParseDate(value)
	if err != nil {
		return false, err
	}

	switch operator {
	case ">":
		return date.After(threshold), nil
	case "<":
		return date.Before(threshold), nil
	case ">=":
		return date.After(threshold) || date.Equal(threshold), nil
	case "<=":
		return date.Before(threshold) || date.Equal(threshold), nil
	case "=":
		y1, m1, d1 := date.Date()
		y2, m2, d2 := threshold.Date()
		return y1 == y2 && m1 == m2 && d1 == d2, nil
	default:
		return false, nil
	}
}

// evaluateBool handles true/false flags
func evaluateBool(actual bool, value, operator string) bool {
	expected := strings.ToLower(value) == "true"
	if operator == "!=" {
		return actual != expected
	}
	return actual == expected
}

// FilterPRs is a helper to filter a complete slice
func FilterPRs(prs []types.PullRequest, filters []types.Filter) ([]types.PullRequest, error) {
	var result []types.PullRequest
	for _, pr := range prs {
		match, err := Evaluate(pr, filters)
		if err != nil {
			return nil, err
		}
		if match {
			result = append(result, pr)
		}
	}
	return result, nil
}
