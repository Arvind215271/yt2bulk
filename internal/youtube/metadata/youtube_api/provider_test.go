package youtubeapi

import (
	"context"
	"testing"

	"github.com/Arvind215271/askito/internal/logger"
)

func TestProvider_NilClientHandling(t *testing.T) {
	log := logger.New("test")
	provider := NewProvider(nil, log)

	ctx := context.Background()

	// Test GetVideo with nil client
	_, err := provider.GetVideo(ctx, "test_video_id", nil)
	if err == nil {
		t.Fatalf("expected error when client is nil, got nil")
	}

	// Test GetPlaylistMetadata with nil client
	_, err = provider.GetPlaylistMetadata(ctx, "test_playlist_id", nil)
	if err == nil {
		t.Fatalf("expected error when client is nil, got nil")
	}

	// Test GetPlaylistItems with nil client
	_, err = provider.GetPlaylistItems(ctx, "test_playlist_id", nil)
	if err == nil {
		t.Fatalf("expected error when client is nil, got nil")
	}
}
