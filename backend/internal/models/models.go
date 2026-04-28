package models

import "time"

type Chat struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	PasswordHash string `json:"-"`
	CurrentPTS   int64  `json:"current_pts"`
}

type Message struct {
	ID        string    `json:"id"`
	ChatID    string    `json:"chat_id"`
	Nickname  string    `json:"nickname"`
	Content   string    `json:"content"`
	PTS       int64     `json:"pts"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateChatRequest struct {
	Title    string `json:"title"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type JoinChatRequest struct {
	Title    string `json:"title"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type ChatResponse struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Nickname   string `json:"nickname"`
	CurrentPTS int64  `json:"current_pts"`
}