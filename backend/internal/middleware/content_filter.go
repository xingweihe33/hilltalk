package middleware

import "strings"

type ContentFilter struct{ words []string }

func NewContentFilter(words []string) ContentFilter {
	result := make([]string, 0, len(words))
	for _, word := range words {
		if value := strings.ToLower(strings.TrimSpace(word)); value != "" {
			result = append(result, value)
		}
	}
	return ContentFilter{words: result}
}
func (f ContentFilter) Match(values ...string) (string, bool) {
	for _, value := range values {
		lower := strings.ToLower(value)
		for _, word := range f.words {
			if strings.Contains(lower, word) {
				return word, true
			}
		}
	}
	return "", false
}
