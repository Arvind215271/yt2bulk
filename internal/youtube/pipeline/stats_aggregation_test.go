package pipeline_test

import (
	"context"
	"testing"

	"github.com/Arvind215271/askito/internal/cache"
	"github.com/Arvind215271/askito/internal/logger"
	"github.com/Arvind215271/askito/internal/youtube"
	"github.com/Arvind215271/askito/internal/youtube/description"
	"github.com/Arvind215271/askito/internal/youtube/fields"
	youtubeurl "github.com/Arvind215271/askito/internal/youtube/input"
	"github.com/Arvind215271/askito/internal/youtube/metadata"
	"github.com/Arvind215271/askito/internal/youtube/pipeline"
	"github.com/Arvind215271/askito/internal/youtube/planner"
	"github.com/Arvind215271/askito/internal/youtube/signal"
	"github.com/Arvind215271/askito/internal/youtube/stats"
	"github.com/Arvind215271/askito/internal/youtube/subtitle"
	"github.com/Arvind215271/askito/internal/youtube/transcript"
)

type mockMetaProviderAgg struct {
	getVideoFunc func(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error)
}

func (m *mockMetaProviderAgg) GetVideo(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error) {
	return m.getVideoFunc(ctx, videoID, st)
}
func (m *mockMetaProviderAgg) GetPlaylistItems(ctx context.Context, playlistID string, st *stats.MetadataStats) ([]youtube.PlaylistItem, error) {
	return nil, nil
}
func (m *mockMetaProviderAgg) GetPlaylistMetadata(ctx context.Context, playlistID string, st *stats.MetadataStats) (youtube.Playlist, error) {
	return youtube.Playlist{}, nil
}

type mockSubFetcherAgg struct {
	getSubtitleFunc func(ctx context.Context, videoID, language, subType, format string) ([]byte, error)
}

func (m *mockSubFetcherAgg) GetSubtitle(ctx context.Context, videoID, language, subType, format string) ([]byte, error) {
	return m.getSubtitleFunc(ctx, videoID, language, subType, format)
}

func TestPipeline_VerifyStatsAggregation(t *testing.T) {
	metaProv := &mockMetaProviderAgg{
		getVideoFunc: func(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error) {
			if st != nil {
				st.YTDLPRequests++
			}
			return youtube.Video{
				ID:    videoID,
				Title: "AggTest",
				SubtitleMetadata: subtitle.SubtitleMetadata{
					Manual: []subtitle.SubtitleTrack{{LanguageCode: "en", Formats: []string{"json3"}}},
				},
			}, nil
		},
	}

	subFetch := &mockSubFetcherAgg{
		getSubtitleFunc: func(ctx context.Context, videoID, language, subType, format string) ([]byte, error) {
			return []byte(`{"events":[{"tStartMs":0,"dDurationMs":1000,"segs":[{"utf8":"Data"}]}]}`), nil
		},
	}

	log := logger.New("test")
	metaSvc := metadata.NewService(nil, metaProv)
	descSvc := description.NewService()
	cacheMgr := cache.NewManager(cache.Config{CacheDir: t.TempDir(), TTLDays: 1, MaxFiles: 100}, log)
	subSvc := subtitle.NewSubtitleService(cacheMgr, log, subFetch)
	transSvc := transcript.NewService()
	sigSvc := signal.NewSignalService()

	svc := pipeline.NewService(metaSvc, descSvc, subSvc, transSvc, sigSvc, log, 1)

	// Invariant Check 1: No Subtitle requested -> Subtitle stats should be completely zero (no fabricated attempts).
	t.Run("NoSubtitleRequested_ZeroSubtitleStats", func(t *testing.T) {
		fp, _ := fields.NewPlanner([]string{fields.FieldTitle})
		inputs := []youtubeurl.YouTubeInput{{InputType: youtubeurl.InputTypeVideo, ID: "vid1"}}
		ep := planner.Build(inputs, fp)
		req := &pipeline.Request{
			FieldPlanner:  fp,
			ExecutionPlan: ep,
		}

		_, pipelineStats, err := svc.ProcessWithStats(context.Background(), "vid1", req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if pipelineStats.Metadata.Successes != 1 {
			t.Errorf("expected metadata success 1, got %d", pipelineStats.Metadata.Successes)
		}
		if pipelineStats.Subtitle.Attempts != 0 || pipelineStats.Subtitle.Successes != 0 || pipelineStats.Subtitle.ManualRequests != 0 {
			t.Errorf("invariant violated: expected zero subtitle stats when not requested, got %+v", pipelineStats.Subtitle)
		}
	})

	// Invariant Check 2: Both Metadata and Subtitle requested -> Correct namespace separation and aggregation.
	t.Run("BothStagesRequested_DistinctNamespaces", func(t *testing.T) {
		fp, _ := fields.NewPlanner([]string{fields.FieldTitle, fields.FieldTranscriptText})
		inputs := []youtubeurl.YouTubeInput{{InputType: youtubeurl.InputTypeVideo, ID: "vid2"}}
		ep := planner.Build(inputs, fp)
		req := &pipeline.Request{
			FieldPlanner:  fp,
			ExecutionPlan: ep,
			Subtitle: &subtitle.DownloadRequest{
				VideoID:  "vid2",
				Language: "en",
				Type:     "manual",
				Format:   "json3",
			},
		}

		_, pipelineStats, err := svc.ProcessWithStats(context.Background(), "vid2", req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify Metadata namespace
		if pipelineStats.Metadata.YTDLPRequests != 1 || pipelineStats.Metadata.Successes != 1 {
			t.Errorf("unexpected metadata stats: %+v", pipelineStats.Metadata)
		}

		// Verify Subtitle namespace (separated from Metadata)
		if pipelineStats.Subtitle.ManualRequests != 1 || pipelineStats.Subtitle.Successes != 1 {
			t.Errorf("unexpected subtitle stats: %+v", pipelineStats.Subtitle)
		}
	})
}
