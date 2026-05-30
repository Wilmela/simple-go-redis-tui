package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/wilmela/repo-in-memo/internal/domain"
	"github.com/wilmela/repo-in-memo/internal/repositories"
	"github.com/wilmela/repo-in-memo/pkg/redis"
)

// Define structural layout styles using Lip Gloss
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#56f1f4")).
			Padding(0, 1).
			MarginBottom(1)

	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#2563EB"))
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#64748B")).MarginTop(1)
	todoStyle    = lipgloss.NewStyle().PaddingLeft(2)
)

// The model defines the required fields
type model struct {
	repo      domain.TodoRepository
	todos     []*domain.TodoModel
	textInput textinput.Model
	err       error
}

// The model defines initial state
func initialModel(repo domain.TodoRepository) model {
	ti := textinput.New()
	ti.Placeholder = "What needs to be done? (Press Enter to save)"
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50

	return model{
		repo:      repo,
		textInput: ti,
	}
}

func (m model) fetchTodosCmd() tea.Msg {
	todos, err := m.repo.GetAll(context.Background())
	if err != nil {
		return err
	}
	return todos
}

// Init loads the initial dataset 
func (m model) Init() tea.Cmd {
	return m.fetchTodosCmd
}

// The Update loop (Intercepts user input and updates application state)
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter":
			val := m.textInput.Value()
			if val == "" {
				return m, nil
			}

			newID := int64(len(m.todos) + 1)
			newTodo := domain.NewTodo(newID, val, false)

			// Save directly into your Redis repository layer
			err := m.repo.Create(context.Background(), newTodo)
			if err != nil {
				m.err = err
				return m, nil
			}

			m.textInput.SetValue("")
			return m, m.fetchTodosCmd // Trigger a fresh fetch command to update UI list
		}

	// Handles background database data loads
	case []*domain.TodoModel:
		m.todos = msg
		return m, nil

	case error:
		m.err = msg
		return m, nil
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

// The View renderers the outcome
func (m model) View() string {
	var s strings.Builder
	s.WriteString("\n\n" + titleStyle.Render("📝 TODO IN-MEMO TUI") + "\n\n")

	// Input block field rendering
	s.WriteString(m.textInput.View() + "\n\n")

	// Display ongoing system or data errors if any
	if m.err != nil {
		s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Render(fmt.Sprintf("Error: %v", m.err)) + "\n\n")
	}

	// Render the item list safely
	s.WriteString("Your Tasks:\n")
	if len(m.todos) == 0 {
		s.WriteString(todoStyle.Render(focusedStyle.Render("~ No tasks found. Create one above!")) + "\n")
	} else {
		for _, todo := range m.todos {
			checkbox := "[ ]"
			if todo.IsCompleted {
				checkbox = "[✓]"
			}
			s.WriteString(todoStyle.Render(fmt.Sprintf("%s %s (ID: %d)", checkbox, todo.Title, todo.ID)) + "\n")
		}
	}

	s.WriteString(helpStyle.Render("Press 'q' or 'Ctrl+C' to exit safely."))
	return s.String()
}

func main() {
	rdb := redis.NewRedisCLient("localhost:6379", "", 0)
	defer rdb.Close()

	todoRepo := repositories.NewInMemoryTodoRepo(rdb)

	p := tea.NewProgram(initialModel(todoRepo))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Fatal runtime TUI break: %v\n", err)
		os.Exit(1)
	}
}
