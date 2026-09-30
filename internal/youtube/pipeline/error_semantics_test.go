package pipeline_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Arvind215271/askito/internal/youtube"
	"github.com/Arvind215271/askito/internal/youtube/fields"
	"github.com/Arvind215271/askito/internal/youtube/pipeline"
	"github.com/Arvind215271/askito/internal/youtube/planner"
	"github.com/Arvind215271/askito/internal/youtube/stats"
	"github.com/Arvind215271/askito/internal/youtube/subtitle"
)

func TestPipeline_NilRequestOrPlan(t *testing.T) {
	svc := setupPipelineService(t, &mockMetaProvider{}, &mockSubFetcher{})

	rc := &pipeline.ResourceContext{Video: &youtube.Video{ID: "vid1"}}

	// Test nil request
	rc.Request = nil
	video, _ := svc.ProcessResourceWithStats(context.Background(), rc, true)
	if video == nil || len(video.Errors) == 0 {
		t.Errorf("expected error for nil request")
	}

	// Test nil plan
	rc.Request = &pipeline.Request{ExecutionPlan: nil}
	video, _ = svc.ProcessResourceWithStats(context.Background(), rc, true)
	if video == nil || len(video.Errors) == 0 {
		t.Errorf("expected error for nil plan")
	}
}

func TestPipeline_CancellationBeforeStage(t *testing.T) {
	svc := setupPipelineService(t, &mockMetaProvider{}, &mockSubFetcher{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	fp, _ := fields.NewPlanner([]string{fields.FieldTitle})
	ep := &planner.ExecutionPlan{Stages: []planner.Stage{planner.StageMetadata}}
	req := &pipeline.Request{FieldPlanner: fp, ExecutionPlan: ep}
	rc := &pipeline.ResourceContext{Video: &youtube.Video{ID: "vid1"}, Request: req}

	video, _ := svc.ProcessResourceWithStats(ctx, rc, false)
	if video != nil {
		t.Errorf("expected nil result on cancelled context")
	}
}

func TestPipeline_StrictVsFaultTolerantSubtitles(t *testing.T) {
	metaProv := &mockMetaProvider{
		getVideoFunc: func(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error) {
			return youtube.Video{
				ID:    videoID,
				Title: "Vid",
				SubtitleMetadata: subtitle.SubtitleMetadata{
					Manual: []subtitle.SubtitleTrack{{LanguageCode: "en", Formats: []string{"json3"}}},
				},
			}, nil
		},
	}

	subFetcher := &mockSubFetcher{
		getSubtitleFunc: func(ctx context.Context, videoID, language, subType, format string) ([]byte, error) {
			return nil, errors.New("subtitle download failed")
		},
	}

	svc := setupPipelineService(t, metaProv, subFetcher)

	fp, _ := fields.NewPlanner([]string{fields.FieldTitle, fields.FieldTranscriptText})
	ep := &planner.ExecutionPlan{Stages: []planner.Stage{planner.StageSubtitle}}
	req := &pipeline.Request{
		FieldPlanner:  fp,
		ExecutionPlan: ep,
		Subtitle: &subtitle.DownloadRequest{
			Type:     "manual",
			Language: "en",
			Format:   "json3",
		},
	}
	rc := &pipeline.ResourceContext{Video: &youtube.Video{ID: "vid1"}, Request: req}

	// Strict mode should return nil video on subtitle failure
	videoStrict, _ := svc.ProcessResourceWithStats(context.Background(), rc, false)
	if videoStrict != nil {
		t.Errorf("expected nil video in strict mode upon subtitle failure, got %+v", videoStrict)
	}

	// Fault-tolerant mode should attach error and return video
	videoFT, _ := svc.ProcessResourceWithStats(context.Background(), rc, true)
	if videoFT == nil || len(videoFT.Errors) == 0 {
		t.Errorf("expected error attached in fault-tolerant mode")
	}
}
