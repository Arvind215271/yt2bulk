package sqlite_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Arvind215271/askito/internal/youtube/usage/storage/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sqlite.UserRepository {
	ctx := context.Background()
	db, err := sqlite.NewDB(":memory:")
	require.NoError(t, err)

	err = sqlite.RunMigrations(ctx, db)
	require.NoError(t, err)

	t.Cleanup(func() {
		db.Close()
	})

	return sqlite.NewUserRepository(db)
}

func TestEnsureUser_Idempotency(t *testing.T) {
	ctx := context.Background()
	repo := setupTestDB(t)

	userID := "user-123"

	// First ensure
	err := repo.EnsureUser(ctx, userID)
	assert.NoError(t, err)

	// Second ensure (idempotent)
	err = repo.EnsureUser(ctx, userID)
	assert.NoError(t, err)
}

func TestGetDailyUsage_Missing(t *testing.T) {
	ctx := context.Background()
	repo := setupTestDB(t)

	userID := "user-456"
	date := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)

	// Ensure user exists first due to FK constraint if required, or test directly
	err := repo.EnsureUser(ctx, userID)
	require.NoError(t, err)

	usage, err := repo.GetDailyUsage(ctx, userID, date)
	assert.NoError(t, err)
	assert.Equal(t, 0, usage)
}

func TestAddUsage_And_GetDailyUsage(t *testing.T) {
	ctx := context.Background()
	repo := setupTestDB(t)

	userID := "user-789"
	date := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)

	err := repo.EnsureUser(ctx, userID)
	require.NoError(t, err)

	// Add usage
	err = repo.AddUsage(ctx, userID, date, 5)
	assert.NoError(t, err)

	// Get usage
	usage, err := repo.GetDailyUsage(ctx, userID, date)
	assert.NoError(t, err)
	assert.Equal(t, 5, usage)

	// Add more usage (multiple increments)
	err = repo.AddUsage(ctx, userID, date, 3)
	assert.NoError(t, err)

	usage, err = repo.GetDailyUsage(ctx, userID, date)
	assert.NoError(t, err)
	assert.Equal(t, 8, usage)
}

func TestUsage_Isolation(t *testing.T) {
	ctx := context.Background()
	repo := setupTestDB(t)

	userA := "user-A"
	userB := "user-B"
	date1 := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
	date2 := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)

	require.NoError(t, repo.EnsureUser(ctx, userA))
	require.NoError(t, repo.EnsureUser(ctx, userB))

	// Add usage for userA on date1
	require.NoError(t, repo.AddUsage(ctx, userA, date1, 10))
	// Add usage for userA on date2
	require.NoError(t, repo.AddUsage(ctx, userA, date2, 20))
	// Add usage for userB on date1
	require.NoError(t, repo.AddUsage(ctx, userB, date1, 5))

	// Verify isolation
	usageA1, err := repo.GetDailyUsage(ctx, userA, date1)
	assert.NoError(t, err)
	assert.Equal(t, 10, usageA1)

	usageA2, err := repo.GetDailyUsage(ctx, userA, date2)
	assert.NoError(t, err)
	assert.Equal(t, 20, usageA2)

	usageB1, err := repo.GetDailyUsage(ctx, userB, date1)
	assert.NoError(t, err)
	assert.Equal(t, 5, usageB1)

	usageB2, err := repo.GetDailyUsage(ctx, userB, date2)
	assert.NoError(t, err)
	assert.Equal(t, 0, usageB2)
}

func TestAddUsage_Concurrent(t *testing.T) {
	ctx := context.Background()
	repo := setupTestDB(t)

	userID := "concurrent-user"
	date := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)

	require.NoError(t, repo.EnsureUser(ctx, userID))

	var wg sync.WaitGroup
	workers := 50
	incrementsPerWorker := 10

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerWorker; j++ {
				_ = repo.AddUsage(ctx, userID, date, 1)
			}
		}()
	}

	wg.Wait()

	usage, err := repo.GetDailyUsage(ctx, userID, date)
	assert.NoError(t, err)
	assert.Equal(t, workers*incrementsPerWorker, usage)
}
