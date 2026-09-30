# Design Proposal: DailyUsage and UsageAmount Domain Models

## Problem
The application requires a robust accounting and statistics tracking mechanism for YouTube resource processing (metadata, subtitles, playlists, and pipeline activities). The design must incorporate:
1. **UTC Dates**: Granular daily tracking anchored strictly to UTC dates to avoid timezone discrepancies.
2. **Anonymous Identity Alignment**: Seamless alignment with anonymous identity models (e.g., client tokens, session identifiers, hashed fingerprints) without leaking personally identifiable information (PII).
3. **Internal Stats Structure Alignment**: Harmonizing with existing structures in [`internal/youtube/stats/model.go`](internal/youtube/stats/model.go) (such as `MetadataStats`, `SubtitleStats`, `PlaylistStats`, and `ProcessStats`).

---

## Relevant Existing Architecture
- Existing stats structures are defined in [`internal/youtube/stats/model.go`](internal/youtube/stats/model.go), offering aggregation methods (`Add`).
- Resource identity handles are defined in the resource packages, allowing distinction between different resource types (videos, playlists, etc.).
- The system follows clean architecture principles separating domain models, services, and infrastructure handlers.

---

## Design

### 1. `UsageAmount` Model
The `UsageAmount` model represents fine-grained resource counters and processing metrics for a specific scope or operational window. It embeds and extends the existing statistical primitives.

```go
package stats

import "time"

// UsageAmount captures quantitative metrics and accounting units for operations.
type UsageAmount struct {
	RequestsCount   int64         `json:"requests_count"`
	SuccessCount    int64         `json:"success_count"`
	FailureCount    int64         `json:"failure_count"`
	CacheHitCount   int64         `json:"cache_hit_count"`
	CacheMissCount  int64         `json:"cache_miss_count"`
	UpstreamFetch   int64         `json:"upstream_fetch"`
	ProcessingTime  time.Duration `json:"processing_time"`
	
	// Granular breakdown aligned with internal/youtube/stats
	MetadataStats   MetadataStats `json:"metadata_stats"`
	SubtitleStats   SubtitleStats `json:"subtitle_stats"`
	PlaylistStats   PlaylistStats `json:"playlist_stats"`
}

// Add aggregates another UsageAmount into the receiver.
func (u *UsageAmount) Add(other UsageAmount) {
	u.RequestsCount += other.RequestsCount
	u.SuccessCount += other.SuccessCount
	u.FailureCount += other.FailureCount
	u.CacheHitCount += other.CacheHitCount
	u.CacheMissCount += other.CacheMissCount
	u.UpstreamFetch += other.UpstreamFetch
	u.ProcessingTime += other.ProcessingTime

	u.MetadataStats.Add(other.MetadataStats)
	u.SubtitleStats.Add(other.SubtitleStats)
	u.PlaylistStats.Add(other.PlaylistStats)
}
```

### 2. `DailyUsage` Model
The `DailyUsage` model aggregates `UsageAmount` metrics per calendar day in **UTC**, tied to an **anonymous identity** (e.g., hashed client fingerprint or anonymous session token).

```go
package stats

import (
	"time"
)

// DailyUsage aggregates usage amounts per anonymous identity on a specific UTC day.
type DailyUsage struct {
	// AnonymousIdentity represents an opaque, privacy-preserving identifier 
	// (e.g., hashed IP/User-Agent fingerprint or anonymous session ID).
	AnonymousIdentity string `json:"anonymous_identity"`

	// UtcDate represents the calendar date in UTC (normalized to midnight: 2026-09-30 00:00:00 UTC).
	UtcDate time.Time `json:"utc_date"`

	// Amount aggregates the usage metrics for this day and identity.
	Amount UsageAmount `json:"amount"`

	// LastUpdated records the exact timestamp of the last modification.
	LastUpdated time.Time `json:"last_updated"`
}

// NewDailyUsage creates a normalized DailyUsage instance anchored to UTC midnight.
func NewDailyUsage(anonymousIdentity string, t time.Time) DailyUsage {
	utcYear, utcMonth, utcDay := t.UTC().Date()
	normalizedDate := time.Date(utcYear, utcMonth, utcDay, 0, 0, 0, 0, time.UTC)

	return DailyUsage{
		AnonymousIdentity: anonymousIdentity,
		UtcDate:           normalizedDate,
		Amount:            UsageAmount{},
		LastUpdated:       time.Now().UTC(),
	}
}

// RecordActivity updates the DailyUsage with a new UsageAmount and updates the timestamp.
func (d *DailyUsage) RecordActivity(amount UsageAmount) {
	d.Amount.Add(amount)
	d.LastUpdated = time.Now().UTC()
}
```

---

## Affected Components
- [`internal/youtube/stats/model.go`](internal/youtube/stats/model.go): Extend with `UsageAmount` and `DailyUsage` definitions.
- [`internal/youtube/stats/model_test.go`](internal/youtube/stats/model_test.go): Add unit tests validating UTC date normalization, anonymous identity binding, and aggregation logic.

---

## Data / Control Flow
1. **Request Ingestion**: Incoming requests carry anonymous identity headers or tokens.
2. **Pipeline Execution**: Resources are processed, producing `ProcessStats` and granular metrics.
3. **Accounting Service**:
   - Extracts the current UTC date (`time.Now().UTC()`).
   - Normalizes it to midnight.
   - Retrieves or initializes the `DailyUsage` record for the anonymous identity.
   - Invokes `RecordActivity` to merge the new `UsageAmount`.
4. **Persistence / Cache**: Stores the updated `DailyUsage` record.

---

## Edge Cases & Constraints
- **Timezone Drift**: All dates are explicitly converted and truncated using `.UTC()` and `time.Date(..., time.UTC)` to prevent local timezone leakage.
- **Anonymous Identity Collision/Privacy**: Identities must be non-reversible hashes or opaque tokens; raw PII (emails, real user IDs) is strictly prohibited.
- **Concurrent Updates**: Daily usage accumulators must support thread-safe increments or be handled via atomic/transactional database upserts.

---

## Verification Requirements
- Unit test ensuring `UtcDate` is always normalized to 00:00:00 UTC regardless of input timezone.
- Unit test verifying anonymous identity immutability and correct aggregation via `Add()`.
- Compatibility test with existing [`internal/youtube/stats`](internal/youtube/stats) structures.
