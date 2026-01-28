package main

import (
	"fmt"
	"os"

	"clane/internal/config"
	"clane/internal/store"
	"clane/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	dbPath := config.DBPath()
	if dbPath == "" {
		fmt.Fprintln(os.Stderr, "unable to determine database path")
		os.Exit(1)
	}

	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open store: %v\n", err)
		os.Exit(1)
	}
	defer st.Close()

	model := ui.New(st, config.ClaudeRoot(), config.CodexRoot())
	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to run: %v\n", err)
		os.Exit(1)
	}
}
