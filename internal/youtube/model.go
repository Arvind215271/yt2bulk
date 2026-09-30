// ./internal/youtube/model.go

package youtube

import (
	"fmt"
	"time"

	"github.com/Arvind215271/askito/internal/youtube/description"
	"github.com/Arvind215271/askito/internal/youtube/subtitle"
	"github.com/Arvind215271/askito/internal/youtube/transcript"
)

// ResourceType defines the type of resource wrapper (e.g. video or playlist).
type ResourceType string

const (
	ResourceTypeVideo    ResourceType = "video"
	ResourceTypePlaylist ResourceType = "playlist"
)

// ResourceIdentity uniquely identifies a resource.
type ResourceIdentity struct {
	Type ResourceType `json:"type"`
	ID   string       `json:"id"`
}

// NewVideoIdentity creates a new identity for a video.
func NewVideoIdentity(id string) ResourceIdentity {
	return ResourceIdentity{
		Type: ResourceTypeVideo,
		ID:   id,
	}
}

// NewPlaylistIdentity creates a new identity for a playlist.
func NewPlaylistIdentity(id string) ResourceIdentity {
	return ResourceIdentity{
		Type: ResourceTypePlaylist,
		ID:   id,
	}
}

// Validate ensures the identity is valid.
func (r *ResourceIdentity) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("resource identity ID cannot be empty")
	}
	switch r.Type {
	case ResourceTypeVideo, ResourceTypePlaylist:
		return nil
	default:
		return fmt.Errorf("invalid resource type: %s", r.Type)
	}
}

// Resource represents a mixed-resource API wrapper container.
type Resource struct {
	Identity ResourceIdentity `json:"identity"`
	Video    *Video           `json:"video,omitempty"`
	Playlist *Playlist        `json:"playlist,omitempty"`
}

// ID returns the resource ID.
// Deprecated: Use Identity.ID.
func (r *Resource) ID() string {
	return r.Identity.ID
}

// Type returns the resource type.
// Deprecated: Use Identity.Type.
func (r *Resource) Type() ResourceType {
	return r.Identity.Type
}

// Error represents an error encountered during video or playlist processing.
type Error struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

// Thumbnail represents a video or playlist thumbnail image at a specific resolution.
type Thumbnail struct {
	URL    string `json:"url"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

// PlaylistItem is a lightweight snapshot returned by the playlist API.
//
// It exists only as an optimization during pipeline execution and is
// never exposed directly by the public API.
type PlaylistItem struct {
	VideoID string `json:"video_id"`

	// Playlist metadata
	Position int       `json:"position"`
	AddedAt  time.Time `json:"added_at"`

	// Video snapshot
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`

	Duration  time.Duration `json:"duration,omitempty"`
	ViewCount uint64        `json:"view_count,omitempty"`

	// Channel snapshot
	ChannelID    string `json:"channel_id,omitempty"`
	ChannelTitle string `json:"channel_title,omitempty"`

	// URLs
	URL string `json:"url,omitempty"`

	// Thumbnails
	Thumbnails []Thumbnail `json:"thumbnails,omitempty"`

	// Playlist/video status
	PrivacyStatus string `json:"privacy_status,omitempty"`
}

// PlaylistVideo represents a fully processed video that belongs to a playlist,
// including its playlist-specific context like position and added timestamp.
type PlaylistVideo struct {
	Video

	Position int       `json:"position"`
	AddedAt  time.Time `json:"added_at"`
}

// Playlist represents a YouTube playlist along with its aggregated metadata,
// statistics, internal snapshot items, and fully processed videos.
type Playlist struct {
	// Identity
	ID string `json:"id"`

	// Metadata
	Title         string      `json:"title"`
	Description   string      `json:"description"`
	ChannelID     string      `json:"channel_id"`
	ChannelTitle  string      `json:"channel_title"`
	Thumbnails    []Thumbnail `json:"thumbnails,omitempty"`
	Tags          []string    `json:"tags,omitempty"`
	PrivacyStatus string      `json:"privacy_status"`
	PublishedAt   time.Time   `json:"published_at"`
	ModifiedAt    time.Time   `json:"modified_at"`

	// Statistics
	ItemCount int `json:"item_count"`

	// Internal
	// Items is a lightweight snapshot returned by the playlist API.
	// It exists only as an optimization during pipeline execution and is
	// never exposed directly by the public API.
	Items []PlaylistItem `json:"-"`

	// Public
	Videos []PlaylistVideo `json:"videos,omitempty"`

	// Errors
	Errors []Error `json:"errors,omitempty"`
}

// Video represents everything known about a single YouTube video,
// including metadata, transcripts, descriptions, subtitles, and errors.
type Video struct {
	// Identity
	ID string `json:"id"`

	// Basic metadata
	Title       string    `json:"title"`
	Tags        []string  `json:"tags,omitempty"`
	CategoryID  string    `json:"category_id"`
	PublishedAt time.Time `json:"published_at"`

	// Channel
	ChannelID    string `json:"channel_id"`
	ChannelTitle string `json:"channel_title"`

	// Statistics
	ViewCount    uint64 `json:"view_count"`
	LikeCount    uint64 `json:"like_count"`
	CommentCount uint64 `json:"comment_count"`

	// Duration
	Duration          string  `json:"duration"`
	DurationSeconds   int64   `json:"duration_seconds"`
	DurationMinutes   float64 `json:"duration_minutes"`
	DurationTimestamp string  `json:"duration_timestamp"`

	// Description
	Description         string               `json:"description"`
	DescriptionMetadata description.Metadata `json:"description_metadata,omitempty"`
	DescriptionChapters string               `json:"description_chapters"`
	DescriptionLinks    []string             `json:"description_links"`
	DescriptionEmails   []string             `json:"description_emails"`
	DescriptionCleaned  string               `json:"description_cleaned"`

	// Subtitle
	SubtitleMetadata subtitle.SubtitleMetadata `json:"subtitle_metadata"`

	// Transcript
	Transcript       *transcript.Transcript `json:"transcript,omitempty"`
	TranscriptText   string                 `json:"transcript_text"`
	TranscriptSignal string                 `json:"transcript_signal"`

	// Analysis
	// (Reserved for future analysis extensions)

	// Misc
	Thumbnails          []Thumbnail `json:"thumbnails,omitempty"`
	CaptionAvailable    bool        `json:"caption_available"`
	PrivacyStatus       string      `json:"privacy_status"`
	LiveBroadcastStatus string      `json:"live_broadcast_status"`

	// Errors
	Errors []Error `json:"errors,omitempty"`
}
