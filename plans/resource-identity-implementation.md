# Implementation Details: Resource Identity and Types

## Overview
Implemented the `ResourceType` enumeration and `ResourceIdentity` structure in [`internal/youtube/model.go`](internal/youtube/model.go) following the design specified in [`plans/resource-identity-design.md`](plans/resource-identity-design.md).

## Changes Made
1. **`ResourceType` & `ResourceIdentity`**:
   - Added `ResourceType` values (`video`, `playlist`).
   - Created `ResourceIdentity` struct with `Type` and `ID` fields and its `Validate()` method.
2. **Explicit Type Conversion Helpers**:
   - Implemented `NewVideoIdentity(id string)` and `NewPlaylistIdentity(id string)` helper functions.
3. **Refactoring `youtube.Resource`**:
   - Embedded `ResourceIdentity` directly as the `Identity` field.
4. **Backward Compatibility**:
   - Added deprecated `ID()` and `Type()` wrapper methods on `youtube.Resource` to ensure zero disruption to existing callers.
