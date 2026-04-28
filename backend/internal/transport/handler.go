package transport

import (
	"context"
	"encoding/json"
	"keygram/internal/models"
	"keygram/internal/service"
	"net/http"
	"strconv"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Handler struct {
	svc *service.ChatService
}

func NewHandler(svc *service.ChatService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateChat(w http.ResponseWriter, r *http.Request) {
	var req models.CreateChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	chat, err := h.svc.CreateChat(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chat)
}

func (h *Handler) JoinChat(w http.ResponseWriter, r *http.Request) {
	var req models.JoinChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	chat, err := h.svc.JoinChat(r.Context(), req)
	if err != nil {
		http.Error(w, "Invalid credentials", 401)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chat)
}

func (h *Handler) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	chatID := r.URL.Query().Get("chat_id")
	nickname := r.URL.Query().Get("nickname")
	lastPTSStr := r.URL.Query().Get("last_pts")
	lastPTS, _ := strconv.ParseInt(lastPTSStr, 10, 64)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	msgs, _ := h.svc.GetHistory(ctx, chatID, lastPTS)
	for _, m := range msgs {
		if err := conn.WriteJSON(m); err != nil {
			return
		}
	}

	pubsub := h.svc.SubscribeChat(ctx, chatID)
	defer pubsub.Close()

	go func() {
		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				var message models.Message
				if err := json.Unmarshal([]byte(msg.Payload), &message); err != nil {
					continue
				}
				if err := conn.WriteJSON(message); err != nil {
					cancel()
					return
				}
			}
		}
	}()

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var data struct {
			Content string `json:"content"`
		}
		if err := json.Unmarshal(msgBytes, &data); err != nil {
			continue
		}
		h.svc.SendMessage(ctx, chatID, nickname, data.Content)
	}
}