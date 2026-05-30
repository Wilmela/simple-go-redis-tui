.PHONY: dev-start down tui

dev-start:
	docker compose up -d
	@echo "Starting app"
	@sleep 3
	air
	@sleep 3

down:
	docker compose down

tui:
	go run ./cmd/tui/main.go