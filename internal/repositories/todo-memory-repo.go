package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/wilmela/repo-in-memo/internal/domain"
)

type inMemoryTodoRepo struct {
	rdb *redis.Client
}

func NewInMemoryTodoRepo(rdb *redis.Client) domain.TodoRepository {
	return &inMemoryTodoRepo{rdb}
}

func (t *inMemoryTodoRepo) Create(ctx context.Context, todo *domain.TodoModel) error {
	cacheKey := fmt.Sprintf(`todo:%d`, todo.ID)
	data, err := json.Marshal(todo)
	if err != nil {
		return err
	}

	return t.rdb.Set(ctx, cacheKey, data, 24*7*time.Hour).Err()
}

func (t *inMemoryTodoRepo) GetByID(ctx context.Context, ID int64) (*domain.TodoModel, error) {
	cacheKey := fmt.Sprintf(`todo:%d`, ID)
	data, err := t.rdb.Get(ctx, cacheKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("Todo key %v, not found.", cacheKey)
		}
		return nil, err
	}

	var todo domain.TodoModel
	err = json.Unmarshal([]byte(data), &todo)
	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (t *inMemoryTodoRepo) GetAll(ctx context.Context) ([]*domain.TodoModel, error) {
	// 1. Find all keys matching our pattern using SCAN (safer than KEYS)
	var keys []string
	iter := t.rdb.Scan(ctx, 0, "todo:*", 0).Iterator()

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return nil, err
	}

	// 2. If no keys exist, return an empty slice immediately
	if len(keys) == 0 {
		return []*domain.TodoModel{}, nil
	}

	// 3. Fetch all payloads at once using MGET (much faster than a loop)
	values, err := t.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	// 4. Parse the JSON strings back into your domain slice
	todos := make([]*domain.TodoModel, 0, len(values))
	for _, val := range values {
		// MGet can return nil values if keys expired midway; skip them safely
		if val == nil {
			continue
		}

		var todo domain.TodoModel
		// val comes out of the library as an interface{}, so we cast it to string
		err = json.Unmarshal([]byte(val.(string)), &todo)
		if err != nil {
			return nil, err
		}
		todos = append(todos, &todo)
	}

	return todos, nil
}

func (t *inMemoryTodoRepo) Update(ctx context.Context, todo *domain.TodoModel) error {
	cacheKey := fmt.Sprintf(`todo:%d`, todo.ID)
	data, err := json.Marshal(todo)
	if err != nil {
		return err
	}

	return t.rdb.Set(ctx, cacheKey, data, 24*7*time.Hour).Err()
}
