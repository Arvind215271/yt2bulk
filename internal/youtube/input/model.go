package youtubeurl

import (
	"fmt"

	"github.com/Arvind215271/askito/internal/youtube"
)

type InputType string

const (
	InputTypeVideo    InputType = "video"
	InputTypePlaylist InputType = "playlist"
)

type YouTubeInput struct {
	InputType     InputType
	ID            string
	OriginalURL   string
	NormalizedURL string
}

// ToResourceIdentity converts a YouTubeInput to a ResourceIdentity.
func (y *YouTubeInput) ToResourceIdentity() (youtube.ResourceIdentity, error) {
	if y.ID == "" {
		return youtube.ResourceIdentity{}, fmt.Errorf("YouTubeInput ID is empty")
	}

	var resType youtube.ResourceType
	switch y.InputType {
	case InputTypeVideo:
		resType = youtube.ResourceTypeVideo
	case InputTypePlaylist:
		resType = youtube.ResourceTypePlaylist
	default:
		return youtube.ResourceIdentity{}, fmt.Errorf("unknown input type: %s", y.InputType)
	}

	identity := youtube.ResourceIdentity{
		Type: resType,
		ID:   y.ID,
	}

	if err := identity.Validate(); err != nil {
		return youtube.ResourceIdentity{}, fmt.Errorf("invalid identity: %w", err)
	}

	return identity, nil
}

type ParseItemResult struct {
	Input *YouTubeInput
	Error error
	Raw   string
}

type LineResult struct {
	Line   int
	Raw    string
	Input  *YouTubeInput
	Error  error
}