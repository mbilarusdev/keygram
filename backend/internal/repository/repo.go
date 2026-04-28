package repository

import (
	"context"
	"encoding/json"
	"keygram/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type ChatRepository struct {
	db    *pgxpool.Pool
	redis *redis.Client
}

func NewChatRepository(db *pgxpool.Pool, rdb *redis.Client) *ChatRepository {
	return &ChatRepository{db: db, redis: rdb}
}

func (r *ChatRepository) CreateChat(ctx context.Context, title, passwordHash string) (*models.Chat, error) {
	chat := &models.Chat{
		ID:           uuid.New().String(),
		Title:        title,
		PasswordHash: passwordHash,
		CurrentPTS:   0,
	}
	_, err := r.db.Exec(ctx, "INSERT INTO chats (id, title, password_hash) VALUES ($1, $2, $3)", chat.ID, chat.Title, chat.PasswordHash)
	if err != nil {
		return nil, err
	}
	return chat, nil
}

func (r *ChatRepository) GetChatByTitle(ctx context.Context, title string) (*models.Chat, error) {
	var chat models.Chat
	err := r.db.QueryRow(ctx, "SELECT id, title, password_hash, current_pts FROM chats WHERE title = $1", title).
		Scan(&chat.ID, &chat.Title, &chat.PasswordHash, &chat.CurrentPTS)
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *ChatRepository) SaveMessage(ctx context.Context, chatID, nickname, content string) (*models.Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var pts int64
	err = tx.QueryRow(ctx, "UPDATE chats SET current_pts = current_pts + 1 WHERE id = $1 RETURNING current_pts", chatID).Scan(&pts)
	if err != nil {
		return nil, err
	}

	msg := &models.Message{
		ID:       uuid.New().String(),
		ChatID:   chatID,
		Nickname: nickname,
		Content:  content,
		PTS:      pts,
	}

	_, err = tx.Exec(ctx, "INSERT INTO messages (id, chat_id, nickname, content, pts) VALUES ($1, $2, $3, $4, $5)",
		msg.ID, msg.ChatID, msg.Nickname, msg.Content, msg.PTS)
	if err != nil {
		return nil, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}
	return msg, nil
}

func (r *ChatRepository) GetMessagesFromPTS(ctx context.Context, chatID string, fromPTS int64) ([]models.Message, error) {
	rows, err := r.db.Query(ctx, "SELECT id, nickname, content, pts, created_at FROM messages WHERE chat_id = $1 AND pts > $2 ORDER BY pts ASC", chatID, fromPTS)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := make([]models.Message, 0)
	for rows.Next() {
		var m models.Message
		m.ChatID = chatID
		if err := rows.Scan(&m.ID, &m.Nickname, &m.Content, &m.PTS, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return msgs, nil
}

func (r *ChatRepository) PublishMessage(ctx context.Context, chatID string, msg *models.Message) {
	data, _ := json.Marshal(msg)
	r.redis.Publish(ctx, "chat:"+chatID, data)
}

func (r *ChatRepository) SubscribeChat(ctx context.Context, chatID string) *redis.PubSub {
	return r.redis.Subscribe(ctx, "chat:"+chatID)
}