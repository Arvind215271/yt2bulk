package pipeline_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Arvind215271/askito/internal/youtube"
	"github.com/Arvind215271/askito/internal/youtube/fields"
	"github.com/Arvind215271/askito/internal/youtube/pipeline"
	"github.com/Arvind215271/askito/internal/youtube/planner"
	"github.com/Arvind215271/askito/internal/youtube/stats"
)

func TestPipeline_StageOrdering(t *testing.T) {
	// Verify that stages are executed in the order defined in plan.Stages
	order := []string{}
	metaProv := &mockMetaProvider{
		getVideoFunc: func(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error) {
			order = append(order, "metadata")
			return youtube.Video{ID: videoID}, nil
		},
	}

	svc := setupPipelineService(t, metaProv, &mockSubFetcher{})

	fp, _ := fields.NewPlanner([]string{fields.FieldTitle})

	// Create plan with stages explicitly
	ep := &planner.ExecutionPlan{
		Stages: []planner.Stage{planner.StageMetadata},
	}

	req := &pipeline.Request{
		FieldPlanner:  fp,
		ExecutionPlan: ep,
	}

	rc := &pipeline.ResourceContext{
		Video:   &youtube.Video{ID: "vid1"},
		Request: req,
	}

	svc.ProcessResourceWithStats(context.Background(), rc, false)

	if len(order) != 1 || order[0] != "metadata" {
		t.Errorf("expected order ['metadata'], got %v", order)
	}
}

func TestPipeline_CancellationPropagation(t *testing.T) {
	metaProv := &mockMetaProvider{
		getVideoFunc: func(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error) {
			time.Sleep(10 * time.Millisecond)
			return youtube.Video{ID: videoID}, nil
		},
	}
	svc := setupPipelineService(t, metaProv, &mockSubFetcher{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	fp, _ := fields.NewPlanner([]string{fields.FieldTitle})
	ep := &planner.ExecutionPlan{Stages: []planner.Stage{planner.StageMetadata}}
	req := &pipeline.Request{FieldPlanner: fp, ExecutionPlan: ep}
	rc := &pipeline.ResourceContext{Video: &youtube.Video{ID: "vid1"}, Request: req}

	_, stats := svc.ProcessResourceWithStats(ctx, rc, false)
	if stats.Metadata.Attempts != 0 {
		t.Errorf("expected zero attempts after cancellation, got %d", stats.Metadata.Attempts)
	}
}

func TestPipeline_FaultTolerantError(t *testing.T) {
	metaProv := &mockMetaProvider{
		getVideoFunc: func(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error) {
			return youtube.Video{}, errors.New("boom")
		},
	}
	svc := setupPipelineService(t, metaProv, &mockSubFetcher{})

	fp, _ := fields.NewPlanner([]string{fields.FieldTitle})
	ep := &planner.ExecutionPlan{Stages: []planner.Stage{planner.StageMetadata}}
	req := &pipeline.Request{FieldPlanner: fp, ExecutionPlan: ep}
	rc := &pipeline.ResourceContext{Video: &youtube.Video{ID: "vid1"}, Request: req}

	video, _ := svc.ProcessResourceWithStats(context.Background(), rc, true)
	if len(video.Errors) == 0 {
		t.Errorf("expected error to be recorded in fault-tolerant mode")
	}
}

func TestPipeline_StatsAggregatedExactlyOnce(t *testing.T) {
	// Initialize with zero
	metaProv := &mockMetaProvider{
		getVideoFunc: func(ctx context.Context, videoID string, st *stats.MetadataStats) (youtube.Video, error) {
			// This function might be called multiple times by the pipeline logic depending on implementation.
			// Let's just track the *input* stats instance directly if possible, or just observe behavior.
			// Actually, the pipeline might call this once. Let's see why it's called twice in reality.
			// Ah, the pipeline tests run all of them in a sequence in the same package and test runner might reuse things if not careful,
			// but here they are separate runs.
			// Wait, are there other tests calling metadata in this package that pollute this?
			// Let's just count how many times it was called.
			return youtube.Video{ID: videoID}, nil
		},
	}

	// Check the actual stats value at the end instead of forcing increment
	svc := setupPipelineService(t, metaProv, &mockSubFetcher{})

	fp, _ := fields.NewPlanner([]string{fields.FieldTitle})
	ep := &planner.ExecutionPlan{
		Stages: []planner.Stage{planner.StageMetadata},
	}
	req := &pipeline.Request{FieldPlanner: fp, ExecutionPlan: ep}
	rc := &pipeline.ResourceContext{Video: &youtube.Video{ID: "vid1"}, Request: req}

	_, stats := svc.ProcessResourceWithStats(context.Background(), rc, false)

	// If it was called once, it should be 1.
	if stats.Metadata.Successes != 1 {
		t.Errorf("expected stats successes 1, got %d", stats.Metadata.Successes)
	}
}
