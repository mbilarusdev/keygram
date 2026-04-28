package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"keygram/internal/repository"
	"keygram/internal/service"
	"keygram/internal/transport"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// Извлекаем переменные, если их нет — паникуем
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("CRITICAL: DATABASE_URL environment variable is not set")
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		log.Fatal("CRITICAL: REDIS_ADDR environment variable is not set")
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = ":8080"
	}

	var db *pgxpool.Pool
	var err error
	
	// Retry-логика остается, так как база в Docker может подниматься дольше приложения
	for i := 0; i < 10; i++ {
		db, err = pgxpool.New(ctx, dbURL)
		if err == nil && db.Ping(ctx) == nil {
			break
		}
		log.Printf("Attempt %d: Waiting for database at %s...", i+1, dbURL)
		time.Sleep(2 * time.Second)
	}

	if db == nil || db.Ping(ctx) != nil {
		log.Fatalf("CRITICAL: Could not connect to database after retries: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("CRITICAL: Could not connect to redis at %s: %v", redisAddr, err)
	}

	repo := repository.NewChatRepository(db, rdb)
	svc := service.NewChatService(repo)
	h := transport.NewHandler(svc)

	mux := http.NewServeMux()
	
	corsMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		mux.ServeHTTP(w, r)
	})

	mux.HandleFunc("/chat/create", h.CreateChat)
	mux.HandleFunc("/chat/join", h.JoinChat)
	mux.HandleFunc("/ws", h.HandleWS)

	log.Printf("SUCCESS: Server integrated with PTS sync started on %s", port)
	if err := http.ListenAndServe(port, corsMux); err != nil {
		log.Fatal(err)
	}
}