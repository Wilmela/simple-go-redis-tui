package services

import (
	"context"

	"github.com/wilmela/repo-in-memo/internal/domain"
)

type Services struct {
	repo domain.TodoRepository
}

func NewTodoService(repo domain.TodoRepository) *Services {
	return &Services{repo}
}

func (srv *Services) Create(ctx context.Context, todo *domain.TodoModel) error {
	err := srv.repo.Create(ctx, todo)
	if err != nil {
		return err
	}
	return nil
}

func (srv *Services) GetByID(ctx context.Context, ID int64) (*domain.TodoModel, error) {
	todo, err := srv.repo.GetByID(ctx, ID)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (srv *Services) GetAll(ctx context.Context) ([]*domain.TodoModel, error) {
	todos, err := srv.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return todos, nil
}

func (srv *Services) Update(ctx context.Context, todo *domain.TodoModel) error {
	err := srv.repo.Update(ctx, todo)
	if err != nil {
		return err
	}
	return nil
}
