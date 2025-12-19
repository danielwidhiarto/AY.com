package repository

import (
	"context"
	"log"
	"thread-service/genproto/thread"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ThreadRepository struct {
	DB *pgxpool.Pool
}

func NewThreadRepository(db *pgxpool.Pool) *ThreadRepository {
	return &ThreadRepository{DB: db}
}

func (r *ThreadRepository) Create(ctx context.Context, req *thread.CreateThreadRequest) (*thread.Thread, error) {
	query := `
		INSERT INTO threads (user_id, content, reply_permission, scheduled_at, is_posted)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	var id int32
	var createdAt time.Time // ✅ ini dia

	err := r.DB.QueryRow(ctx, query,
		req.UserId,
		req.Content,
		req.ReplyPermission,
		req.ScheduledAt,
		req.IsPosted,
	).Scan(&id, &createdAt)
	if err != nil {
		return nil, err
	}

	return &thread.Thread{
		Id:              id,
		UserId:          req.UserId,
		Content:         req.Content,
		ReplyPermission: req.ReplyPermission,
		CreatedAt:       createdAt.Format(time.RFC3339), // ✅ cocok untuk JSON
		IsPosted:        req.IsPosted,
	}, nil
}

func (r *ThreadRepository) GetThreadsByUser(ctx context.Context, userID int32) ([]*thread.Thread, error) {
	log.Printf("🔍 GetThreadsByUser: querying threads for user_id=%d", userID)
	query := `
		SELECT id, user_id, content, reply_permission, scheduled_at, is_posted, created_at
		FROM threads
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.DB.Query(ctx, query, userID)
	if err != nil {
		log.Printf("❌ SQL error for user_id=%d: %v", userID, err)
		return nil, err
	}
	defer rows.Close()

	var threads []*thread.Thread
	for rows.Next() {
		var t thread.Thread
		var scheduledAt *string
		var createdAt time.Time // ✅ simpan dulu di time.Time
		if err := rows.Scan(
			&t.Id, &t.UserId, &t.Content, &t.ReplyPermission,
			&scheduledAt, &t.IsPosted, &createdAt,
		); err != nil {
			log.Printf("⚠️ scan error (skipping): %v", err)
			continue
		}
		log.Printf("  • scanned thread id=%d content=%q", t.Id, t.Content)
		if scheduledAt != nil {
			t.ScheduledAt = scheduledAt
		}
		threads = append(threads, &t)
	}

	log.Printf("🔍 GetThreadsByUser: found %d rows for user_id=%d", len(threads), userID)
	return threads, nil
}

func (r *ThreadRepository) GetByID(ctx context.Context, id int32) (*thread.Thread, error) {
	query := `
		SELECT id, user_id, content, reply_permission, scheduled_at, is_posted, created_at
		FROM threads
		WHERE id = $1
	`

	var t thread.Thread
	var scheduledAt *string

	err := r.DB.QueryRow(ctx, query, id).Scan(
		&t.Id,
		&t.UserId,
		&t.Content,
		&t.ReplyPermission,
		&scheduledAt,
		&t.IsPosted,
		&t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if scheduledAt != nil {
		t.ScheduledAt = scheduledAt
	}

	return &t, nil
}
