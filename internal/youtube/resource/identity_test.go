package resource_test

import (
	"testing"

	"github.com/Arvind215271/askito/internal/youtube"
	youtubeurl "github.com/Arvind215271/askito/internal/youtube/input"
)

func TestResourceIdentity(t *testing.T) {
	t.Run("ValidVideoIdentity", func(t *testing.T) {
		id := "vid123"
		identity := youtube.NewVideoIdentity(id)
		if identity.Type != youtube.ResourceTypeVideo {
			t.Errorf("expected type %s, got %s", youtube.ResourceTypeVideo, identity.Type)
		}
		if identity.ID != id {
			t.Errorf("expected ID %s, got %s", id, identity.ID)
		}
		if err := identity.Validate(); err != nil {
			t.Errorf("expected valid identity, got error: %v", err)
		}
	})

	t.Run("ValidPlaylistIdentity", func(t *testing.T) {
		id := "pl123"
		identity := youtube.NewPlaylistIdentity(id)
		if identity.Type != youtube.ResourceTypePlaylist {
			t.Errorf("expected type %s, got %s", youtube.ResourceTypePlaylist, identity.Type)
		}
		if identity.ID != id {
			t.Errorf("expected ID %s, got %s", id, identity.ID)
		}
		if err := identity.Validate(); err != nil {
			t.Errorf("expected valid identity, got error: %v", err)
		}
	})

	t.Run("Distinctness", func(t *testing.T) {
		vID := youtube.NewVideoIdentity("123")
		pID := youtube.NewPlaylistIdentity("123")

		if vID.Type == pID.Type {
			t.Errorf("video and playlist identities should have distinct types")
		}
	})

	t.Run("NormalizationFromInput", func(t *testing.T) {
		input := youtubeurl.YouTubeInput{
			InputType: youtubeurl.InputTypeVideo,
			ID:        "vid456",
		}
		identity, err := input.ToResourceIdentity()
		if err != nil {
			t.Fatalf("failed to convert input to identity: %v", err)
		}
		if identity.Type != youtube.ResourceTypeVideo || identity.ID != "vid456" {
			t.Errorf("unexpected identity: %+v", identity)
		}
	})

	t.Run("InvalidInputs", func(t *testing.T) {
		tests := []struct {
			name     string
			identity youtube.ResourceIdentity
		}{
			{"EmptyID", youtube.ResourceIdentity{Type: youtube.ResourceTypeVideo, ID: ""}},
			{"InvalidType", youtube.ResourceIdentity{Type: "unknown", ID: "123"}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if err := tt.identity.Validate(); err == nil {
					t.Errorf("expected error for %s, got nil", tt.name)
				}
			})
		}
	})
}
