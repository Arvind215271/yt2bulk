package stats

import (
	"reflect"
	"testing"
)

func TestTitleCharCount(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		expected int
	}{
		{
			name:     "empty title",
			title:    "",
			expected: 0,
		},
		{
			name:     "simple ASCII title",
			title:    "Hello World",
			expected: 11,
		},
		{
			name:     "unicode and special characters",
			title:    "Go 🚀 Programming — 101%",
			expected: 23,
		},
		{
			name:     "multiple spaces and symbols",
			title:    "   Python & Go   ",
			expected: 17,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TitleCharCount(tt.title)
			if got != tt.expected {
				t.Errorf("TitleCharCount(%q) = %d; expected %d", tt.title, got, tt.expected)
			}
		})
	}
}

func TestTitleWordCount(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		expected int
	}{
		{
			name:     "empty title",
			title:    "",
			expected: 0,
		},
		{
			name:     "whitespace only",
			title:    "   \t\n  ",
			expected: 0,
		},
		{
			name:     "standard sentence",
			title:    "Learning Go Programming Fast",
			expected: 4,
		},
		{
			name:     "multiple consecutive spaces and tabs",
			title:    "Hello   World  \t From Go",
			expected: 4,
		},
		{
			name:     "emojis and symbols mixed",
			title:    "Go 🚀 101: Ultimate Guide!",
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TitleWordCount(tt.title)
			if got != tt.expected {
				t.Errorf("TitleWordCount(%q) = %d; expected %d", tt.title, got, tt.expected)
			}
		})
	}
}

func TestCalculateTagStats(t *testing.T) {
	tests := []struct {
		name     string
		tags     []string
		expected TagStats
	}{
		{
			name: "nil or empty tags",
			tags: nil,
			expected: TagStats{
				IndividualLengths: []int{},
				TotalCount:        0,
			},
		},
		{
			name: "empty slice tags",
			tags: []string{},
			expected: TagStats{
				IndividualLengths: []int{},
				TotalCount:        0,
			},
		},
		{
			name: "single tag",
			tags: []string{"golang"},
			expected: TagStats{
				IndividualLengths: []int{6},
				TotalCount:        6,
			},
		},
		{
			name: "multiple tags with emojis and spaces",
			tags: []string{"go", "🚀 programming", "tutorial!"},
			expected: TagStats{
				IndividualLengths: []int{2, 13, 9},
				TotalCount:        24,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateTagStats(tt.tags)
			if got.TotalCount != tt.expected.TotalCount {
				t.Errorf("CalculateTagStats(%v) TotalCount = %d; expected %d", tt.tags, got.TotalCount, tt.expected.TotalCount)
			}
			if !reflect.DeepEqual(got.IndividualLengths, tt.expected.IndividualLengths) {
				t.Errorf("CalculateTagStats(%v) IndividualLengths = %v; expected %v", tt.tags, got.IndividualLengths, tt.expected.IndividualLengths)
			}
		})
	}
}
