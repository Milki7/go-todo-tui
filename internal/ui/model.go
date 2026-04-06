package ui

import (
	"github.com/Milki7/go-todo-tui/internal/db"
)

type Focus int

const (
	SidebarFocus Focus = iota
	MainListFocus
)

type Model struct {
	// Data from SQLite
	Categories []db.Category
	Tasks      []db.Task

	// Selection state
	SidebarCursor int
	TaskCursor    int
	Focused       Focus

	// Terminal sizing for Lip Gloss
	Width  int
	Height int

	// Error handling
	Err error
}

// NewModel initializes the state with some defaults
func NewModel() Model {
	return Model{
		Focused:       SidebarFocus, // Start in the sidebar
		SidebarCursor: 0,
		TaskCursor:    0,
	}
}
