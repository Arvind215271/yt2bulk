package description

import (
	// "encoding/json"
	"regexp"
	"strings"
	//"github.com/Arvind215271/yt2bulk/internal/youtube"
)

type HashtagMetadata struct {
	Hashtags []string       `json:"hashtags"`
	Count    map[string]int `json:"count"`
}

type Metadata struct {
	Chapters Chapters        `json:"chapters"`
	Links    []string        `json:"links"`
	Emails   []string        `json:"emails"`
	Hashtags HashtagMetadata `json:"hashtags"`
	Cleaned  string          `json:"cleaned"`
}

var (
	linkRegex    = regexp.MustCompile(`https?://[^\s]+`)
	emailRegex   = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	hashtagRegex = regexp.MustCompile(`#[a-zA-Z0-9_]+`)
)

func ProcessDescription(description string) Metadata {
	chapters := ExtractChapters(description)

	return Metadata{
		Chapters: chapters,
		Links:    extractLinks(description),
		Emails:   extractEmails(description),
		Hashtags: extractHashtags(description),
		Cleaned:  cleanDescription(description),
	}
}

func extractLinks(description string) []string {
	return linkRegex.FindAllString(description, -1)
}

func extractEmails(description string) []string {
	return emailRegex.FindAllString(description, -1)
}

func extractHashtags(description string) HashtagMetadata {
	rawHashtags := hashtagRegex.FindAllString(description, -1)

	uniqueHashtags := make(map[string]struct{})
	hashtagCount := make(map[string]int)

	for _, h := range rawHashtags {
		uniqueHashtags[h] = struct{}{}
		hashtagCount[h]++
	}

	var hashtags []string
	for h := range uniqueHashtags {
		hashtags = append(hashtags, h)
	}

	return HashtagMetadata{
		Hashtags: hashtags,
		Count:    hashtagCount,
	}
}

func cleanDescription(description string) string {
	// Remove chapters
	cleaned := description
	chapters := ExtractChapters(description)
	cleaned = strings.ReplaceAll(cleaned, chapters.Text(), "")

	// Remove links
	for _, link := range extractLinks(description) {
		cleaned = strings.ReplaceAll(cleaned, link, "")
	}

	// Remove emails
	for _, email := range extractEmails(description) {
		cleaned = strings.ReplaceAll(cleaned, email, "")
	}

	// Remove hashtags
	for _, hashtag := range extractHashtags(description).Hashtags {
		cleaned = strings.ReplaceAll(cleaned, hashtag, "")
	}

	return strings.TrimSpace(cleaned)
}
