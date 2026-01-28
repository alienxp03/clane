package discover

import "strings"

const PreviewWordLimit = 200

// TruncateWords limits a string to maxWords words, preserving spacing with single spaces.
func TruncateWords(text string, maxWords int) string {
	if maxWords <= 0 {
		return ""
	}
	words := strings.Fields(text)
	if len(words) <= maxWords {
		return strings.Join(words, " ")
	}
	return strings.Join(words[:maxWords], " ")
}
