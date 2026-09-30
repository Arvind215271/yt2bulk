package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) EnsureUser(ctx context.Context, userID string) error {
	query := `INSERT INTO users (id) VALUES (?) ON CONFLICT(id) DO NOTHING`
	_, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to ensure user %s: %w", userID, err)
	}
	return nil
}

func (r *UserRepository) GetDailyUsage(ctx context.Context, userID string, date time.Time) (int, error) {
	query := `SELECT usage_count FROM user_usage WHERE user_id = ? AND usage_date = ?`

	// SQLite date format YYYY-MM-DD
	dateStr := date.Format("2006-01-02")

	var count int
	err := r.db.QueryRowContext(ctx, query, userID, dateStr).Scan(&count)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get daily usage for user %s on %s: %w", userID, dateStr, err)
	}

	return count, nil
}

func (r *UserRepository) AddUsage(ctx context.Context, userID string, date time.Time, amount int) error {
	query := `
		INSERT INTO user_usage (user_id, usage_date, usage_count)
		VALUES (?, ?, ?)
		ON CONFLICT(user_id, usage_date) 
		DO UPDATE SET usage_count = usage_count + excluded.usage_count;
	`

	dateStr := date.Format("2006-01-02")

	_, err := r.db.ExecContext(ctx, query, userID, dateStr, amount)
	if err != nil {
		return fmt.Errorf("failed to add usage for user %s on %s: %w", userID, dateStr, err)
	}

	return nil
}
