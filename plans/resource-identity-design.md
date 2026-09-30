# Architectural Design: Resource Identity and Types

## Problem Statement
The current system lacks a unified, provider-agnostic representation of resource identity. `youtube.Resource` and `youtubeurl.YouTubeInput` have disparate models, leading to potential inconsistency and difficulty in handling different provider types (YouTube, etc.) uniformly.

## Design Proposal

### 1. `ResourceType` Enumeration
We maintain `ResourceType` to clearly identify the nature of a resource.

```go
type ResourceType string

const (
    ResourceTypeVideo    ResourceType = "video"
    ResourceTypePlaylist ResourceType = "playlist"
)
```

### 2. `ResourceIdentity` Structure
A canonical, provider-agnostic structure to uniquely identify a resource.

```go
type ResourceIdentity struct {
    Type ResourceType `json:"type"`
    ID   string       `json:"id"`
}
```

### 3. Validation Invariants
To ensure data integrity, `ResourceIdentity` must adhere to these invariants:
- **`Type`**: Must be a valid `ResourceType` (e.g., `Video` or `Playlist`).
- **`ID`**: Must be non-empty and stripped of any URL prefixes or suffixes.

```go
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
```

### 4. Integration Strategy
- **`youtubeurl.YouTubeInput`**: This will act as the source of truth for parsing inputs, and map to `ResourceIdentity`.
- **`youtube.Resource`**: Will be refactored to embed `ResourceIdentity` for consistent identification across all resource handlers.

## Flow Diagram

```mermaid
graph TD
    A[Input URL/String] --> B[YouTubeInput Parser]
    B --> C{Validation}
    C -->|Valid| D[ResourceIdentity]
    D --> E[Resource Processing Pipeline]
    E --> F[youtube.Resource Result]
```
