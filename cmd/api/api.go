package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/wilmela/repo-in-memo/internal/handlers"
	"github.com/wilmela/repo-in-memo/pkg/jsonio"
)

type application struct {
	cfg          config
	todoHandlers *handlers.TodoHandler
}

func (app *application) SetUpRouter() http.Handler {
	r := http.NewServeMux()

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		jsonio.ReturnedJson(w, http.StatusOK, "Hello world")
	})

	r.HandleFunc("POST /create", app.todoHandlers.CreateHandler)
	r.HandleFunc("GET /todos/{ID}", app.todoHandlers.GetOneHandler)
	r.HandleFunc("GET /todos", app.todoHandlers.GetAllHandler)
	r.HandleFunc("PATCH /todos/{ID}/status", app.todoHandlers.UpdateCompleteHandler)
	r.HandleFunc("PATCH /todos/{ID}/title", app.todoHandlers.UpdateTitleHandler)

	return r
}

func (app *application) RunServer(h http.Handler) error {
	srv := &http.Server{
		Handler:        h,
		Addr:           app.cfg.Port,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	slog.Info("Server running.", "Port:", app.cfg.Port)
	return srv.ListenAndServe()
}

type config struct {
	Port string
}
