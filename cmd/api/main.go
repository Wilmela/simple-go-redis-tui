package main

import (
	"os"

	"github.com/wilmela/repo-in-memo/internal/handlers"
	"github.com/wilmela/repo-in-memo/internal/repositories"
	"github.com/wilmela/repo-in-memo/internal/services"
	"github.com/wilmela/repo-in-memo/pkg/redis"
)

func main() {
	cfg := config{
		Port: ":8080",
	}

	rdb := redis.NewRedisCLient("localhost:6379", "", 0)

	defer rdb.Close()

	repo := repositories.NewInMemoryTodoRepo(rdb)
	svc := services.NewTodoService(repo)
	h := handlers.NewTodoHandler(*svc)

	app := application{
		cfg:          cfg,
		todoHandlers: h,
	}

	routes := app.SetUpRouter()
	if err := app.RunServer(routes); err != nil {
		os.Exit(1)
	}
}
