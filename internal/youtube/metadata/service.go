package metadata

import (
	"context"

	"github.com/Arvind215271/askito/internal/youtube"
	"github.com/Arvind215271/askito/internal/youtube/stats"
)

type Service struct {
	apiProvider   Provider
	ytdlpProvider Provider
}

func NewService(
	apiProvider Provider,
	ytdlpProvider Provider,
) *Service {
	return &Service{
		apiProvider:   apiProvider,
		ytdlpProvider: ytdlpProvider,
	}
}

func (s *Service) GetPlaylistMetadataWithStats(
	ctx context.Context,
	playlistID string,
	providerType ProviderType,
) (youtube.Playlist, stats.MetadataStats, error) {
	var st stats.MetadataStats
	st.Attempts++

	var playlist youtube.Playlist
	var err error

	useAPI := (providerType == ProviderAPI)
	if useAPI && s.hasAPIProvider() {
		playlist, err = s.apiProvider.GetPlaylistMetadata(ctx, playlistID, &st)
	} else {
		// Default to ytdlp provider, with youtube_api as a fallback if ytdlp fails
		if s.ytdlpProvider != nil {
			playlist, err = s.ytdlpProvider.GetPlaylistMetadata(ctx, playlistID, &st)
			if err != nil && s.hasAPIProvider() {
				st.Fallbacks++
				playlist, err = s.apiProvider.GetPlaylistMetadata(ctx, playlistID, &st)
			}
		} else if s.hasAPIProvider() {
			playlist, err = s.apiProvider.GetPlaylistMetadata(ctx, playlistID, &st)
		} else {
			err = youtube.Err.Playlist.FetchFailed()
		}
	}

	if err != nil {
		st.Failures++
		return youtube.Playlist{}, st, err
	}

	st.Successes++
	return playlist, st, nil
}

func (s *Service) GetPlaylistMetadata(
	ctx context.Context,
	playlistID string,
	providerType ProviderType,
) (youtube.Playlist, error) {
	playlist, _, err := s.GetPlaylistMetadataWithStats(ctx, playlistID, providerType)
	return playlist, err
}

func (s *Service) GetPlaylistItemsWithStats(
	ctx context.Context,
	playlistID string,
	providerType ProviderType,
) ([]youtube.PlaylistItem, stats.MetadataStats, error) {
	var st stats.MetadataStats
	st.Attempts++

	var items []youtube.PlaylistItem
	var err error

	useAPI := (providerType == ProviderAPI)
	if useAPI && s.hasAPIProvider() {
		items, err = s.apiProvider.GetPlaylistItems(ctx, playlistID, &st)
	} else {
		// Default to ytdlp provider, with youtube_api as a fallback if ytdlp fails
		if s.ytdlpProvider != nil {
			items, err = s.ytdlpProvider.GetPlaylistItems(ctx, playlistID, &st)
			if err != nil && s.hasAPIProvider() {
				st.Fallbacks++
				items, err = s.apiProvider.GetPlaylistItems(ctx, playlistID, &st)
			}
		} else if s.hasAPIProvider() {
			items, err = s.apiProvider.GetPlaylistItems(ctx, playlistID, &st)
		} else {
			err = youtube.Err.Playlist.FetchFailed()
		}
	}

	if err != nil {
		st.Failures++
		return nil, st, err
	}

	st.Successes++
	return items, st, nil
}

func (s *Service) GetPlaylistItems(
	ctx context.Context,
	playlistID string,
	providerType ProviderType,
) ([]youtube.PlaylistItem, error) {
	items, _, err := s.GetPlaylistItemsWithStats(ctx, playlistID, providerType)
	return items, err
}

func (s *Service) GetVideoWithStats(
	ctx context.Context,
	videoID string,
	providerType ProviderType,
) (youtube.Video, stats.MetadataStats, error) {
	var st stats.MetadataStats
	st.Attempts++

	var video youtube.Video
	var err error

	useAPI := (providerType == ProviderAPI)
	if useAPI && s.hasAPIProvider() {
		video, err = s.apiProvider.GetVideo(ctx, videoID, &st)
	} else {
		// Default to ytdlp provider, with youtube_api as a fallback if ytdlp fails
		if s.ytdlpProvider != nil {
			video, err = s.ytdlpProvider.GetVideo(ctx, videoID, &st)
			if err != nil && s.hasAPIProvider() {
				st.Fallbacks++
				video, err = s.apiProvider.GetVideo(ctx, videoID, &st)
			}
		} else if s.hasAPIProvider() {
			video, err = s.apiProvider.GetVideo(ctx, videoID, &st)
		} else {
			err = youtube.Err.Video.FetchFailed()
		}
	}

	if err != nil {
		st.Failures++
		return youtube.Video{}, st, err
	}

	st.Successes++
	return video, st, nil
}

func (s *Service) hasAPIProvider() bool {
	return s.apiProvider != nil
}

func (s *Service) GetVideo(
	ctx context.Context,
	videoID string,
	providerType ProviderType,
) (youtube.Video, error) {
	video, _, err := s.GetVideoWithStats(ctx, videoID, providerType)
	return video, err
}
