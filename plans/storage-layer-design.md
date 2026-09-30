# Storage Layer Design for Feature 019

## Overview
This design proposes introducing a SQLite-based storage layer to support `users` and `user_usage` data. We will use `modernc.org/sqlite` to avoid CGO dependency, maintaining a lightweight and portable architecture.

## 1. Storage Layer Architecture
The storage layer will follow a Repository Pattern to keep persistence logic decoupled from domain logic.

- **Component Structure**:
  - `internal/db/sqlite`: Handles connection pooling, SQLite initialization, and migrations.
  - `internal/repository/user_repo.go`: Defines the repository interface.
  - `internal/repository/sqlite/user_repo.go`: Implements the interface using SQLite.
- **Connection Management**:
  - A central `DB` provider will be initialized at application startup and passed to repositories via dependency injection.
  - SQLite file will be located at `data/app.db`.

## 2. Schema Implementation
```sql
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_usage (
    user_id TEXT NOT NULL,
    usage_date DATE NOT NULL,
    usage_count INTEGER DEFAULT 0,
    PRIMARY KEY (user_id, usage_date),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```
- **Migration Strategy**: Embed migration scripts as strings in Go code, executed sequentially on application startup using a version-tracking table.

## 3. Repository Service Interface
```go
type UserRepository interface {
    EnsureUser(ctx context.Context, userID string) error
    GetDailyUsage(ctx context.Context, userID string, date time.Time) (int, error)
    AddUsage(ctx context.Context, userID string, date time.Time, amount int) error
}
```

## 4. Atomic Mutation Strategy
Use SQLite `ON CONFLICT` for atomic increments:
```sql
INSERT INTO user_usage (user_id, usage_date, usage_count)
VALUES (?, ?, ?)
ON CONFLICT(user_id, usage_date) 
DO UPDATE SET usage_count = usage_count + excluded.usage_count;
```

## 5. Integration
The existing application will consume the `UserRepository` interface. The implementation will be injected via constructor, ensuring the domain layer remains agnostic of the underlying database technology.
