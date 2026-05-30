package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/wilmela/repo-in-memo/internal/domain"
	"github.com/wilmela/repo-in-memo/internal/services"
	"github.com/wilmela/repo-in-memo/pkg/jsonio"
)

type TodoHandler struct {
	svc services.Services
}

func NewTodoHandler(svc services.Services) *TodoHandler {
	return &TodoHandler{svc}
}

type Request struct {
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
}

func (h *TodoHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	body := Request{}

	if err := jsonio.Read(w, r, &body); err != nil {
		jsonio.BadRequest(w, http.StatusBadRequest, err)
		return
	}

	newTodo := domain.NewTodo(3, body.Title, body.IsCompleted)

	ctx := r.Context()
	if err := h.svc.Create(ctx, newTodo); err != nil {
		jsonio.BadRequest(w, http.StatusBadRequest, err)
		return
	}

	jsonio.ReturnedJson(w, http.StatusCreated, newTodo)
}

func (h *TodoHandler) GetOneHandler(w http.ResponseWriter, r *http.Request) {
	ID, err := strconv.ParseInt(r.PathValue("ID"), 10, 60)
	if err != nil {
		jsonio.BadRequest(w, http.StatusBadRequest, err)
		return
	}

	ctx := r.Context()
	todo, err := h.svc.GetByID(ctx, ID)
	if err != nil {
		jsonio.BadRequest(w, http.StatusOK, err)
		return
	}

	jsonio.ReturnedJson(w, http.StatusOK, todo)
}

func (h *TodoHandler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	todos, err := h.svc.GetAll(ctx)
	if err != nil {
		jsonio.BadRequest(w, http.StatusOK, err)
		return
	}

	jsonio.ReturnedJson(w, http.StatusOK, todos)
}

func (h *TodoHandler) UpdateCompleteHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ID, _ := strconv.ParseInt(r.PathValue("ID"), 10, 10)

	todo, err := h.svc.GetByID(ctx, ID)
	if err != nil {
		jsonio.BadRequest(w, http.StatusOK, err)
		return
	}

	completedTodo := domain.TodoModel{
		ID:          todo.ID,
		Title:       todo.Title,
		IsCompleted: !todo.IsCompleted,
	}

	err = h.svc.Update(ctx, &completedTodo)
	if err != nil {
		jsonio.BadRequest(w, http.StatusOK, err)
		return
	}

	jsonio.ReturnedJson(w, http.StatusOK, fmt.Sprintf("Updated: %v", completedTodo))
}

type TitleReq struct {
	Title string `json:"title"`
}

func (h *TodoHandler) UpdateTitleHandler(w http.ResponseWriter, r *http.Request) {
	body := TitleReq{}

	if err := jsonio.Read(w, r, &body); err != nil {
		jsonio.BadRequest(w, http.StatusOK, err)
		return
	}

	ctx := r.Context()

	ID, _ := strconv.ParseInt(r.PathValue("ID"), 10, 10)

	todo, err := h.svc.GetByID(ctx, ID)
	if err != nil {
		jsonio.BadRequest(w, http.StatusOK, err)
		return
	}

	toUpdate := domain.TodoModel{
		ID:          todo.ID,
		Title:       body.Title,
		IsCompleted: todo.IsCompleted,
	}

	err = h.svc.Update(ctx, &toUpdate)
	if err != nil {
		jsonio.BadRequest(w, http.StatusOK, err)
		return
	}

	jsonio.ReturnedJson(w, http.StatusOK, fmt.Sprintf("Updated: %v", toUpdate))
}
