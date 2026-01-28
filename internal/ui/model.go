package ui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"clane/internal/app"
	"clane/internal/discover"
	"clane/internal/model"
	"clane/internal/store"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Mode int

const (
	ModeNormal Mode = iota
	ModeRename
	ModeSearch
	ModeConfirmNew
)

type Model struct {
	store      *store.Store
	claudeRoot string
	codexRoot  string

	sessions []model.Session
	list     list.Model
	mode     Mode
	input    textinput.Model
	status   string
	workload bool
	metrics  []model.WorkloadSummary
	expanded bool
	err      error
	width    int
	height   int
}

type sessionItem struct {
	session model.Session
}

func (s sessionItem) Title() string {
	title := s.session.DisplayTitle
	if strings.TrimSpace(title) == "" {
		title = s.session.SessionID
	}
	return fmt.Sprintf("%s · %s", s.session.Agent, title)
}

func (s sessionItem) Description() string {
	relative := formatRelative(s.session.LastActivityAt)
	preview := s.session.Preview200w
	if preview == "" {
		preview = filepath.Base(s.session.SessionPath)
	}
	return fmt.Sprintf("%s · %s", relative, preview)
}

func (s sessionItem) FilterValue() string {
	return s.Title()
}

func New(store *store.Store, claudeRoot, codexRoot string) Model {
	items := []list.Item{}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Sessions"
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.DisableQuitKeybindings()

	input := textinput.New()
	input.Prompt = "> "
	input.CharLimit = 200

	return Model{
		store:      store,
		claudeRoot: claudeRoot,
		codexRoot:  codexRoot,
		list:       l,
		mode:       ModeNormal,
		input:      input,
	}
}

func (m Model) Init() tea.Cmd {
	return m.refreshCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width/2, msg.Height-4)
		return m, nil
	case refreshMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.sessions = msg.sessions
		m.metrics = msg.metrics
		items := make([]list.Item, 0, len(msg.sessions))
		for _, session := range msg.sessions {
			items = append(items, sessionItem{session: session})
		}
		m.list.SetItems(items)
		m.status = "refreshed"
		return m, nil
	case execFinishedMsg:
		if msg.err != nil {
			m.status = msg.err.Error()
		}
		return m, m.refreshCmd()
	case searchDoneMsg:
		return m.handleSearchDone(msg)
	case errMsg:
		m.err = msg.err
		m.status = msg.err.Error()
		return m, nil
	}

	switch m.mode {
	case ModeRename, ModeSearch:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m.handleInputMode(msg, cmd)
	case ModeConfirmNew:
		return m.handleConfirmNew(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			m.list.CursorDown()
		case "k", "up":
			m.list.CursorUp()
		case "o":
			return m, m.openSelectedCmd()
		case "n":
			m.mode = ModeConfirmNew
			m.status = "Press y to confirm new session (n to cancel)"
		case "r":
			if m.selectedSession() == nil {
				return m, nil
			}
			m.mode = ModeRename
			m.input.SetValue(m.selectedSession().DisplayTitle)
			m.input.Focus()
			m.status = "Rename session"
		case "/":
			m.mode = ModeSearch
			m.input.SetValue("")
			m.input.Focus()
			m.status = "Search sessions"
		case "t":
			m.expanded = !m.expanded
		case "W":
			m.workload = !m.workload
		case "R":
			return m, m.refreshCmd()
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\nPress q to quit.", m.err)
	}

	if m.workload {
		return m.workloadView()
	}

	left := m.list.View()
	right := m.previewView()

	status := m.status
	if m.mode == ModeRename {
		status = "Rename: " + m.input.View()
	} else if m.mode == ModeSearch {
		status = "Search: " + m.input.View()
	}

	footer := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("j/k nav · o open · n new · r rename · / search · t toggle · W workload · R refresh · q quit")

	return lipgloss.JoinHorizontal(lipgloss.Top, left, right) + "\n" + status + "\n" + footer
}

func (m Model) previewView() string {
	selected := m.selectedSession()
	if selected == nil {
		return "\nNo session selected."
	}

	preview := selected.Preview200w
	if m.expanded {
		line, err := discover.LastNonEmptyLine(selected.SessionPath)
		if err == nil && strings.TrimSpace(line) != "" {
			preview = line
		}
	}

	details := []string{
		fmt.Sprintf("Agent: %s", selected.Agent),
		fmt.Sprintf("Session: %s", selected.SessionID),
		fmt.Sprintf("Path: %s", selected.SessionPath),
		fmt.Sprintf("Last: %s", time.Unix(selected.LastActivityAt, 0).Format(time.RFC3339)),
		"",
		"Preview:",
		preview,
	}

	return lipgloss.NewStyle().Padding(1, 2).Width(m.width / 2).Render(strings.Join(details, "\n"))
}

func (m Model) workloadView() string {
	lines := []string{"Workload Summary"}
	for _, summary := range m.metrics {
		lines = append(lines, fmt.Sprintf("%s · sessions: %d · duration: %s", summary.Agent, summary.SessionCount, formatDuration(summary.TotalSeconds)))
	}
	lines = append(lines, "", "Press W to return")
	return lipgloss.NewStyle().Padding(1, 2).Render(strings.Join(lines, "\n"))
}

func (m Model) selectedSession() *model.Session {
	item, ok := m.list.SelectedItem().(sessionItem)
	if !ok {
		return nil
	}
	return &item.session
}

func (m Model) handleInputMode(msg tea.Msg, cmd tea.Cmd) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			value := strings.TrimSpace(m.input.Value())
			switch m.mode {
			case ModeRename:
				selected := m.selectedSession()
				if selected != nil {
					err := m.store.UpdateDisplayTitle(context.Background(), selected.Agent, selected.SessionID, value)
					if err != nil {
						return m, func() tea.Msg { return errMsg{err: err} }
					}
				}
				m.mode = ModeNormal
				m.input.Blur()
				return m, m.refreshCmd()
			case ModeSearch:
				m.mode = ModeNormal
				m.input.Blur()
				if value == "" {
					m.status = "search cancelled"
					return m, nil
				}
				return m, m.searchCmd(value)
			}
		case "esc":
			m.mode = ModeNormal
			m.input.Blur()
			m.status = "cancelled"
			return m, nil
		}
	}
	return m, cmd
}

func (m Model) handleConfirmNew(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "y":
			m.mode = ModeNormal
			return m, m.newSessionCmd()
		case "n", "esc":
			m.mode = ModeNormal
			m.status = "new session cancelled"
		}
	}
	return m, nil
}

func (m Model) refreshCmd() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		sessions, err := app.RefreshSessions(ctx, m.store, m.claudeRoot, m.codexRoot)
		if err != nil {
			return refreshMsg{err: err}
		}
		metrics, err := m.store.WorkloadSummary(ctx)
		if err != nil {
			return refreshMsg{err: err}
		}
		return refreshMsg{sessions: sessions, metrics: metrics}
	}
}

func (m Model) openSelectedCmd() tea.Cmd {
	selected := m.selectedSession()
	if selected == nil {
		return nil
	}
	command := openCommand(selected.Agent, selected.SessionID)
	if command == "" {
		return nil
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return execFinishedMsg{err: err} })
}

func (m Model) newSessionCmd() tea.Cmd {
	selected := m.selectedSession()
	if selected == nil {
		return nil
	}
	command := newSessionCommand(selected.Agent)
	if command == "" {
		return nil
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return execFinishedMsg{err: err} })
}

func (m Model) searchCmd(query string) tea.Cmd {
	outputFile := filepath.Join(os.TempDir(), fmt.Sprintf("clane_search_%d.txt", time.Now().UnixNano()))
	cmdStr := fmt.Sprintf("rg --line-number --no-heading --color=never %s %s %s | fzf > %s", shellEscape(query), shellEscape(m.claudeRoot), shellEscape(m.codexRoot), shellEscape(outputFile))
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return searchDoneMsg{path: outputFile, err: err} })
}

func (m Model) handleSearchDone(msg searchDoneMsg) (tea.Model, tea.Cmd) {
	if msg.path != "" {
		defer os.Remove(msg.path)
	}
	if msg.err != nil {
		m.status = "search cancelled"
		return m, nil
	}
	if msg.path == "" {
		m.status = "search cancelled"
		return m, nil
	}
	data, err := os.ReadFile(msg.path)
	if err != nil {
		m.status = "search failed"
		return m, nil
	}
	line := strings.TrimSpace(string(data))
	if line == "" {
		m.status = "no selection"
		return m, nil
	}
	path := strings.SplitN(line, ":", 2)[0]
	for i, session := range m.sessions {
		if session.SessionPath == path || strings.HasPrefix(path, session.SessionPath) || strings.HasPrefix(path, filepath.Dir(session.SessionPath)) {
			m.list.Select(i)
			m.status = "jumped to result"
			return m, nil
		}
	}
	m.status = "session not found"
	return m, nil
}

func openCommand(agent, sessionID string) string {
	switch agent {
	case "claude":
		return fmt.Sprintf("claude --resume %s", shellEscape(sessionID))
	case "codex":
		return fmt.Sprintf("codex resume %s", shellEscape(sessionID))
	default:
		return ""
	}
}

func newSessionCommand(agent string) string {
	switch agent {
	case "claude":
		return "claude"
	case "codex":
		return "codex"
	default:
		return ""
	}
}

func shellEscape(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func formatRelative(ts int64) string {
	if ts == 0 {
		return "unknown"
	}
	d := time.Since(time.Unix(ts, 0))
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return fmt.Sprintf("%dd ago", int(d.Hours()/24))
}

func formatDuration(seconds int64) string {
	if seconds <= 0 {
		return "0s"
	}
	d := time.Duration(seconds) * time.Second
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

type refreshMsg struct {
	sessions []model.Session
	metrics  []model.WorkloadSummary
	err      error
}

type errMsg struct {
	err error
}

type execFinishedMsg struct {
	err error
}

type searchDoneMsg struct {
	path string
	err  error
}
