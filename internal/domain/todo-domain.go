package domain

import (
	"context"
)

type TodoRepository interface {
	Create(ctx context.Context, todo *TodoModel) error
	GetByID(ctx context.Context, ID int64) (*TodoModel, error)
	GetAll(ctx context.Context) ([]*TodoModel, error)
	Update(context.Context, *TodoModel) error
}

type TodoModel struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
}

func NewTodo(ID int64, Title string, IsCompleted bool) *TodoModel {
	return &TodoModel{
		ID:          ID,
		Title:       Title,
		IsCompleted: IsCompleted,
	}
}
