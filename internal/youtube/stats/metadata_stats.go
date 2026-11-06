package stats

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// TitleCharCount calculates the number of Unicode code points (runes) in the title,
// ensuring proper handling of multilingual characters and emojis.
func TitleCharCount(title string) int {
	return utf8.RuneCountInString(title)
}

// TitleWordCount calculates the number of words in the title by splitting on whitespace,
// correctly ignoring multiple consecutive spaces, leading/trailing spaces, and empty strings.
func TitleWordCount(title string) int {
	fields := strings.FieldsFunc(title, unicode.IsSpace)
	return len(fields)
}

// TagStats holds character count statistics for a collection of video or playlist tags.
type TagStats struct {
	// IndividualLengths contains the character count (rune count) of each individual tag in order.
	IndividualLengths []int `json:"individual_lengths"`
	// TotalCount is the sum of character counts across all tags.
	TotalCount int `json:"total_count"`
}

// CalculateTagStats computes the individual and total character counts for a slice of tags.
// Each tag's length is calculated as its Unicode rune count.
func CalculateTagStats(tags []string) TagStats {
	if len(tags) == 0 {
		return TagStats{
			IndividualLengths: []int{},
			TotalCount:        0,
		}
	}

	lengths := make([]int, len(tags))
	total := 0
	for i, tag := range tags {
		length := utf8.RuneCountInString(tag)
		lengths[i] = length
		total += length
	}

	return TagStats{
		IndividualLengths: lengths,
		TotalCount:        total,
	}
}
