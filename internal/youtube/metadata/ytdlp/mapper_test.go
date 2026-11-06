package ytdlp

import (
	"reflect"
	"testing"
)

func TestMapVideoMetadataAddons(t *testing.T) {
	meta := YTOutput{
		ID:                   "vid123",
		Title:                "Test Video",
		UploadDate:           "20230515",
		Availability:         "public",
		LiveStatus:           "is_live",
		ChannelFollowerCount: 50000,
		Thumbnails: []ThumbnailEntry{
			{
				URL:        "https://example.com/thumb.jpg",
				Width:      1280,
				Height:     720,
				Resolution: "1280x720",
			},
		},
	}

	video := MapVideo(meta)

	if video.PublishedAt.IsZero() {
		t.Errorf("Expected PublishedAt to be parsed, got zero time")
	} else if video.PublishedAt.Year() != 2023 || video.PublishedAt.Month() != 5 || video.PublishedAt.Day() != 15 {
		t.Errorf("Expected PublishedAt to be 2023-05-15, got %v", video.PublishedAt)
	}

	if video.Availability != "public" {
		t.Errorf("Expected Availability to be 'public', got %q", video.Availability)
	}

	if video.LiveBroadcastStatus != "is_live" {
		t.Errorf("Expected LiveBroadcastStatus to be 'is_live', got %q", video.LiveBroadcastStatus)
	}

	if video.ChannelFollowerCount != 50000 {
		t.Errorf("Expected ChannelFollowerCount to be 50000, got %d", video.ChannelFollowerCount)
	}

	if len(video.Thumbnails) != 1 {
		t.Fatalf("Expected 1 thumbnail, got %d", len(video.Thumbnails))
	}

	th := video.Thumbnails[0]
	if th.Resolution != "1280x720" || th.Width != 1280 || th.Height != 720 {
		t.Errorf("Unexpected thumbnail mapping: %+v", th)
	}
}

func TestMapToPlaylistSurfaceMetadata(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]any
		expected PlaylistSurfaceMetadata
	}{
		{
			name: "full fields",
			input: map[string]any{
				"id":             "PL123",
				"title":          "Test Playlist",
				"description":    "Test Description",
				"channel":        "Test Channel",
				"channel_id":     "UC123",
				"thumbnail":      "https://example.com/thumb.jpg",
				"tags":           []any{"tag1", "tag2"},
				"webpage_url":    "https://youtube.com/playlist?list=PL123",
				"uploader":       "Test Uploader",
				"playlist_count": float64(10),
			},
			expected: PlaylistSurfaceMetadata{
				ID:            "PL123",
				Title:         "Test Playlist",
				Description:   "Test Description",
				Channel:       "Test Channel",
				ChannelID:     "UC123",
				Thumbnail:     "https://example.com/thumb.jpg",
				Tags:          []string{"tag1", "tag2"},
				WebpageURL:    "https://youtube.com/playlist?list=PL123",
				Uploader:      "Test Uploader",
				PlaylistCount: 10,
			},
		},
		{
			name: "missing optional fields and different types",
			input: map[string]any{
				"id":             "PL456",
				"title":          "Another Playlist",
				"playlist_count": 5,
				"tags":           []string{"tag3"},
			},
			expected: PlaylistSurfaceMetadata{
				ID:            "PL456",
				Title:         "Another Playlist",
				Description:   "",
				Channel:       "",
				ChannelID:     "",
				Thumbnail:     "",
				Tags:          []string{"tag3"},
				WebpageURL:    "",
				Uploader:      "",
				PlaylistCount: 5,
			},
		},
		{
			name:     "empty map",
			input:    map[string]any{},
			expected: PlaylistSurfaceMetadata{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MapToPlaylistSurfaceMetadata(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("MapToPlaylistSurfaceMetadata() = %+v, want %+v", got, tt.expected)
			}
		})
	}
}
