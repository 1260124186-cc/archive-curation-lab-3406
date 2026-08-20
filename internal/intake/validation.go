package intake

import (
	"regexp"
	"strings"
)

var sourcePattern = regexp.MustCompile(`^[[:alnum:]一-龥][[:alnum:]一-龥 _.-]{2,80}$`)

func ValidSource(source string) bool { return sourcePattern.MatchString(strings.TrimSpace(source)) }

func ValidTag(tag string) bool {
	value := strings.TrimSpace(tag)
	return len(value) >= 2 && len(value) <= 24 && !strings.ContainsAny(value, "|,\n")
}

func CleanTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		if ValidTag(tag) {
			result = append(result, strings.ToLower(strings.TrimSpace(tag)))
		}
	}
	return result
}

func ValidateBatch(item BatchItem) []string {
	item = normalizeValidationItem(item)
	errors := make([]string, 0)
	if !ValidSource(item.Source) {
		errors = append(errors, "source")
	}
	if len(strings.TrimSpace(item.Title)) < 3 {
		errors = append(errors, "title")
	}
	if len(strings.TrimSpace(item.Summary)) < 12 {
		errors = append(errors, "summary")
	}
	return errors
}

func normalizeValidationItem(item BatchItem) BatchItem {
	item.Title = strings.TrimSpace(item.Title)
	item.Summary = strings.TrimSpace(item.Summary)
	return item
}
