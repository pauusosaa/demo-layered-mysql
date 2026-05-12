package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"demo-layered-mysql/internal/handler"
	"demo-layered-mysql/internal/repository"
	"demo-layered-mysql/internal/service"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "demo:demo@tcp(127.0.0.1:3306)/demo?parseTime=true"
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	db, err := openMySQL(dsn)
	if err != nil {
		log.Fatalf("mysql: %v", err)
	}
	defer db.Close()

	repo := repository.NewMySQLArticleRepository(db)
	svc := service.NewArticleService(repo)
	h := handler.NewArticleHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /articles", h.ListArticles)
	mux.HandleFunc("POST /articles", h.CreateArticle)
	mux.HandleFunc("GET /articles/{id}", h.GetArticle)
	mux.HandleFunc("PUT /articles/{id}", h.UpdateArticle)
	mux.HandleFunc("DELETE /articles/{id}", h.DeleteArticle)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
