package repository

import (
	"chat-service/genproto/chat"
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"time"
)

type ChatRepository interface {
	ListConversations(ctx context.Context, userID int32) ([]*chat.ConversationPreview, error)

	CreateChat(ctx context.Context, id, chatType, name string,
		userIDs []int32, createdAt time.Time) error

	SaveMessage(ctx context.Context, id, chatID string, senderID int32,
		content, msgType string, media []*chat.Media, sentAt time.Time) error

	FetchMessages(ctx context.Context, chatID string, page, limit int32) (*chat.GetMessagesResponse, error)

	IsUnsendAllowed(ctx context.Context, messageID string, senderID int32) (bool, error)
	DeleteMessage(ctx context.Context, messageID string) error
	DeleteConversation(ctx context.Context, chatID string, userID int32) error
	AddPeopleToChat(ctx context.Context, chatID string, userIDs []int32) error
	RemovePeopleFromChat(ctx context.Context, chatID string, userIDs []int32) error
	SearchMessages(ctx context.Context, chatID string, query string, page, limit int32) ([]*chat.Message, int32, error)
}

type chatRepo struct{ db *sql.DB }

func NewChatRepository(db *sql.DB) ChatRepository { return &chatRepo{db: db} }

// 1. List conversations of a user
func (r *chatRepo) ListConversations(ctx context.Context, userID int32) ([]*chat.ConversationPreview, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.id,
		       COALESCE(c.name,'')                     AS name,
		       ''                                      AS avatar,          -- TODO: avatar/group icon
		       COALESCE(m.content,'')                 AS last,
		       COALESCE(to_char(m.sent_at,'HH24:MI'),'') AS "when"
		FROM chats c
		JOIN chat_participants p ON p.chat_id = c.id
		LEFT JOIN LATERAL (
			SELECT content, sent_at
			FROM messages
			WHERE chat_id = c.id
			ORDER BY sent_at DESC
			LIMIT 1
		) m ON TRUE
		WHERE p.user_id = $1
		ORDER BY m.sent_at DESC NULLS LAST`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*chat.ConversationPreview
	for rows.Next() {
		var cp chat.ConversationPreview
		if err := rows.Scan(&cp.Id, &cp.Name, &cp.Avatar, &cp.Last, &cp.When); err != nil {
			return nil, err
		}
		list = append(list, &cp)
	}
	return list, nil
}

// 2. Create chat
func (r *chatRepo) CreateChat(ctx context.Context, id, chatType, name string,
	userIDs []int32, createdAt time.Time) error {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO chats (id, type, name, created_by, created_at)
		 VALUES ($1,$2,$3,$4,$5)`,
		id, chatType, name, userIDs[0], createdAt)
	if err != nil {
		return err
	}

	for _, uid := range userIDs {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO chat_participants (chat_id, user_id, joined_at)
			 VALUES ($1,$2,$3)`, id, uid, createdAt)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// 3. Save message
func (r *chatRepo) SaveMessage(ctx context.Context, id, chatID string, senderID int32,
	content, msgType string, media []*chat.Media, sentAt time.Time) error {

	mediaJSON, _ := json.Marshal(media)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO messages (id, chat_id, sender_id, content, type, media, sent_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		id, chatID, senderID, content, msgType, mediaJSON, sentAt)
	return err
}

// 4. Fetch message list (pagination)
func (r *chatRepo) FetchMessages(ctx context.Context, chatID string, page, limit int32) (*chat.GetMessagesResponse, error) {
	offset := (page - 1) * limit
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, chat_id, sender_id, content, type, media, sent_at
		FROM messages
		WHERE chat_id = $1
		ORDER BY sent_at DESC
		LIMIT $2 OFFSET $3`, chatID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []*chat.Message
	for rows.Next() {
		var m chat.Message
		var mediaJSON []byte
		var sentAt time.Time
		if err := rows.Scan(&m.Id, &m.ChatId, &m.SenderId, &m.Content,
			&m.Type, &mediaJSON, &sentAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(mediaJSON, &m.Media)
		m.SentAt = sentAt.Format(time.RFC3339)
		msgs = append(msgs, &m)
	}
	return &chat.GetMessagesResponse{Messages: msgs}, nil
}

// 5. Helpers for unsend
func (r *chatRepo) IsUnsendAllowed(ctx context.Context, messageID string, senderID int32) (bool, error) {
	var createdAt time.Time
	var dbSender int32
	if err := r.db.QueryRowContext(ctx,
		`SELECT sent_at, sender_id FROM messages WHERE id=$1`, messageID).
		Scan(&createdAt, &dbSender); err != nil {
		return false, err
	}
	if dbSender != senderID {
		return false, nil
	}
	return time.Since(createdAt) <= time.Minute, nil
}

func (r *chatRepo) DeleteMessage(ctx context.Context, messageID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM messages WHERE id=$1`, messageID)
	return err
}

func (r *chatRepo) DeleteConversation(ctx context.Context, chatID string, userID int32) error {
	// Hapus percakapan hanya jika user adalah peserta
	_, err := r.db.ExecContext(ctx, `
        DELETE FROM chats
        WHERE id = $1
          AND EXISTS (
              SELECT 1 FROM chat_participants
              WHERE chat_id = $1 AND user_id = $2
          )`, chatID, userID)
	return err
}

func (r *chatRepo) AddPeopleToChat(ctx context.Context, chatID string, userIDs []int32) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, userID := range userIDs {
		_, err := tx.ExecContext(ctx, `
            INSERT INTO chat_participants (chat_id, user_id, joined_at)
            VALUES ($1, $2, $3)
            ON CONFLICT (chat_id, user_id) DO NOTHING`, chatID, userID, time.Now())
		if err != nil {
			return err
		}
	}
	log.Printf("📥 Executing query to add user_ids=%v to chat_id=%s", userIDs, chatID)

	return tx.Commit()
}

func (r *chatRepo) RemovePeopleFromChat(ctx context.Context, chatID string, userIDs []int32) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, userID := range userIDs {
		_, err := tx.ExecContext(ctx, `
            DELETE FROM chat_participants
            WHERE chat_id = $1 AND user_id = $2`, chatID, userID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// 6. Search messages
func (r *chatRepo) SearchMessages(ctx context.Context, chatID string, query string, page, limit int32) ([]*chat.Message, int32, error) {
	offset := (page - 1) * limit

	// Query untuk mencari messages dengan ILIKE (case-insensitive)
	searchQuery := `
        SELECT id, chat_id, sender_id, content, type, media, sent_at
        FROM messages 
        WHERE chat_id = $1 AND content ILIKE $2
        ORDER BY sent_at DESC
        LIMIT $3 OFFSET $4
    `

	// Query untuk menghitung total hasil
	countQuery := `
        SELECT COUNT(*) 
        FROM messages 
        WHERE chat_id = $1 AND content ILIKE $2
    `

	// Eksekusi query pencarian
	rows, err := r.db.QueryContext(ctx, searchQuery, chatID, "%"+query+"%", limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var messages []*chat.Message
	for rows.Next() {
		var msg chat.Message
		var mediaJSON sql.NullString

		err := rows.Scan(
			&msg.Id,
			&msg.ChatId,
			&msg.SenderId,
			&msg.Content,
			&msg.Type,
			&mediaJSON,
			&msg.SentAt,
		)
		if err != nil {
			return nil, 0, err
		}

		// Parse media JSON jika ada
		if mediaJSON.Valid && mediaJSON.String != "" {
			// Implementasi parsing JSON untuk media
			// Sesuaikan dengan struktur data media Anda
		}

		messages = append(messages, &msg)
	}

	// Hitung total hasil
	var totalCount int32
	err = r.db.QueryRowContext(ctx, countQuery, chatID, "%"+query+"%").Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	return messages, totalCount, nil
}
