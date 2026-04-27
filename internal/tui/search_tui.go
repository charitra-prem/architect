package tui

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/history"
	"github.com/chati/architect/internal/search"
)

// SearchModel is the TUI state for search interface
type SearchModel struct {
	// Core components
	agent   *search.Agent
	history *history.Store

	// UI state
	mode        search.Mode
	searchInput textinput.Model
	width       int
	height      int

	// Git context
	rootPath     string
	branch       string
	baseBranch   string
	targetBranch string

	// Results
	response *search.Response
	loading  bool
	err      error

	// Indexing state
	indexing     bool
	indexCurrent int
	indexTotal   int

	// History navigation
	historyEntries []history.Entry
	historyIdx     int
	showHistory    bool

	// Scroll state for results
	scrollOffset int
	resultLines  []string // cached split lines for scrolling
}

// NewSearchModel creates a new search TUI model
func NewSearchModel(rootPath, branch string) (SearchModel, error) {
	ti := textinput.New()
	ti.Placeholder = "Search symbols, functions, classes..."
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 40

	histStore, _ := history.NewStore(rootPath)
	entries, _ := histStore.List(50)

	agent, err := search.NewAgent(rootPath)
	if err != nil {
		return SearchModel{}, fmt.Errorf("failed to create search agent: %w", err)
	}

	return SearchModel{
		agent:          agent,
		history:        histStore,
		searchInput:    ti,
		mode:           search.ModeSymbol,
		rootPath:       rootPath,
		branch:         branch,
		baseBranch:     "main",
		targetBranch:   "HEAD",
		historyEntries: entries,
		historyIdx:     -1,
	}, nil
}

// Init initializes the model
func (m SearchModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		m.startIndexing(),
	)
}

func (m SearchModel) startIndexing() tea.Cmd {
	return func() tea.Msg {
		return indexStartMsg{}
	}
}

// Update handles messages
func (m SearchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		oldWidth := m.width
		m.width = msg.Width
		m.height = msg.Height
		m.searchInput.Width = msg.Width - 10

		// Re-query if width changed significantly and we have content
		if m.response == nil && !m.loading && !m.indexing {
			m.loading = true
			return m, m.runDefaultQuery()
		}
		if oldWidth != 0 && abs(oldWidth-msg.Width) > 10 && m.response != nil && !m.loading {
			// Width changed significantly, re-render
			m.loading = true
			m.scrollOffset = 0
			return m, m.runDefaultQuery()
		}
		// Recache lines on any resize
		m.cacheResultLines()
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			if m.agent != nil {
				m.agent.Close()
			}
			return m, tea.Quit

		case tea.KeyTab:
			m.mode = nextMode(m.mode)
			m.updatePlaceholder()
			m.response = nil
			m.resultLines = nil
			m.loading = true
			m.scrollOffset = 0
			return m, m.runDefaultQuery()

		case tea.KeyEnter:
			if m.searchInput.Value() != "" && !m.loading {
				m.loading = true
				m.scrollOffset = 0
				return m, m.submitQuery()
			}
			return m, nil

		case tea.KeyCtrlR:
			m.indexing = true
			m.indexCurrent = 0
			m.indexTotal = 0
			return m, m.doIndex()

		case tea.KeyUp:
			if m.showHistory || m.searchInput.Value() == "" {
				m.showHistory = true
				if m.historyIdx < len(m.historyEntries)-1 {
					m.historyIdx++
					m.searchInput.SetValue(m.historyEntries[m.historyIdx].Prompt)
				}
				return m, nil
			}

		case tea.KeyDown:
			if m.showHistory {
				if m.historyIdx > 0 {
					m.historyIdx--
					m.searchInput.SetValue(m.historyEntries[m.historyIdx].Prompt)
				} else if m.historyIdx == 0 {
					m.historyIdx = -1
					m.searchInput.SetValue("")
					m.showHistory = false
				}
				return m, nil
			}

		case tea.KeyPgUp:
			m.scrollOffset -= (m.resultsHeight() / 2)
			if m.scrollOffset < 0 {
				m.scrollOffset = 0
			}
			return m, nil

		case tea.KeyPgDown:
			maxScroll := len(m.resultLines) - m.resultsHeight()
			if maxScroll < 0 {
				maxScroll = 0
			}
			m.scrollOffset += (m.resultsHeight() / 2)
			if m.scrollOffset > maxScroll {
				m.scrollOffset = maxScroll
			}
			return m, nil
		}

	case indexStartMsg:
		m.indexing = true
		return m, m.doIndex()

	case indexProgressMsg:
		m.indexCurrent = msg.current
		m.indexTotal = msg.total
		return m, nil

	case indexDoneMsg:
		m.indexing = false
		m.err = msg.err
		if m.response == nil && !m.loading && m.width > 0 {
			m.loading = true
			return m, m.runDefaultQuery()
		}
		return m, nil

	case loadDefaultMsg:
		if m.response == nil && !m.loading && !m.indexing && m.width > 0 {
			m.loading = true
			return m, m.runDefaultQuery()
		}
		return m, nil

	case queryResultMsg:
		m.loading = false
		m.response = msg.response
		m.err = msg.err
		m.cacheResultLines()

		if msg.err == nil && m.history != nil && msg.response != nil {
			m.history.Save(history.Entry{
				Mode:    int(m.mode),
				Prompt:  m.searchInput.Value(),
				Answer:  msg.response.Answer,
				Sources: sourcesToStrings(msg.response.Sources),
			})
			m.historyEntries, _ = m.history.List(50)
		}
		return m, nil
	}

	m.searchInput, cmd = m.searchInput.Update(msg)
	return m, cmd
}

// resultsHeight returns the available lines for results
func (m SearchModel) resultsHeight() int {
	// header=2, searchbar=3, footer=2, padding=2
	used := 9
	if m.indexing {
		used += 2
	}
	h := m.height - used
	if h < 5 {
		h = 5
	}
	return h
}

// cacheResultLines splits the response into lines truncated to width
func (m *SearchModel) cacheResultLines() {
	if m.response == nil {
		m.resultLines = nil
		return
	}

	maxW := m.width - 2
	if maxW < 20 {
		maxW = 20
	}

	raw := strings.Split(m.response.Answer, "\n")
	m.resultLines = make([]string, 0, len(raw))
	for _, line := range raw {
		runes := []rune(line)
		if len(runes) > maxW {
			m.resultLines = append(m.resultLines, string(runes[:maxW-3])+"...")
		} else {
			m.resultLines = append(m.resultLines, line)
		}
	}
}

// nextMode cycles to the next mode
func nextMode(current search.Mode) search.Mode {
	switch current {
	case search.ModeSymbol:
		return search.ModeDiff
	case search.ModeDiff:
		return search.ModeArch
	case search.ModeArch:
		return search.ModeImpact
	case search.ModeImpact:
		return search.ModeCustom
	default:
		return search.ModeSymbol
	}
}

// ────────────── View ──────────────

func (m SearchModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	header := m.renderHeader()
	searchBar := m.renderSearchBar()
	results := m.renderResults()
	footer := m.renderFooter()

	page := lipgloss.JoinVertical(lipgloss.Left,
		header,
		searchBar,
		results,
		footer,
	)

	// Hard-clamp the whole output to terminal size
	return lipgloss.NewStyle().
		MaxWidth(m.width).
		MaxHeight(m.height).
		Render(page)
}

func (m SearchModel) renderHeader() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4"))

	modeStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#7D56F4")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1)

	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))

	var modeInd string
	switch m.mode {
	case search.ModeSymbol:
		modeInd = modeStyle.Render("Symbol")
	case search.ModeDiff:
		modeInd = modeStyle.Render("Diff") + " " + dim.Render(m.baseBranch+" → "+m.targetBranch)
	case search.ModeArch:
		modeInd = modeStyle.Render("Arch")
	case search.ModeImpact:
		modeInd = modeStyle.Render("Impact")
	case search.ModeCustom:
		modeInd = modeStyle.Render("Custom")
	}

	left := titleStyle.Render("Architect") + " " + modeInd
	right := dim.Render(m.branch)

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right) - 2
	if gap < 1 {
		gap = 1
	}

	return left + strings.Repeat(" ", gap) + right + "\n"
}

func (m SearchModel) renderSearchBar() string {
	w := m.width - 2
	if w < 30 {
		w = 30
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(0, 1).
		Width(w)

	prompt := "❯ "
	if m.loading {
		prompt = "⏳ "
	}
	content := prompt + m.searchInput.View()

	if m.showHistory {
		content += "\n"
		content += lipgloss.NewStyle().Foreground(lipgloss.Color("#555")).Render("History:")
		for i, entry := range m.historyEntries {
			if i >= 5 {
				break
			}
			pfx := "  "
			if i == m.historyIdx {
				pfx = "❯ "
			}
			content += "\n" + pfx + "[" + m.modeToString(entry.Mode) + "] " + truncate(entry.Prompt, 40)
		}
	}

	return box.Render(content)
}

func (m SearchModel) renderResults() string {
	if m.loading {
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFCC00"))
		if m.indexing {
			if m.indexTotal > 0 {
				pct := float64(m.indexCurrent) / float64(m.indexTotal) * 100
				return style.Render(fmt.Sprintf("\n  Indexing... %d/%d (%.0f%%)", m.indexCurrent, m.indexTotal, pct))
			}
			return style.Render("\n  Indexing codebase...")
		}
		return style.Render("\n  Searching...")
	}

	if m.err != nil {
		return "\n" + lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Render(fmt.Sprintf("  Error: %v", m.err))
	}

	if m.response == nil || len(m.resultLines) == 0 {
		dim := lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
		return "\n" + dim.Render("  Enter a query and press Enter") +
			"\n" + dim.Render("  Examples: main, NewClient, parseFile")
	}

	maxH := m.resultsHeight()
	total := len(m.resultLines)

	start := m.scrollOffset
	if start >= total {
		start = total - 1
	}
	if start < 0 {
		start = 0
	}
	end := start + maxH
	if end > total {
		end = total
	}

	var sb strings.Builder
	sb.WriteString("\n")
	for _, line := range m.resultLines[start:end] {
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	if total > maxH {
		pct := 0
		if total-maxH > 0 {
			pct = start * 100 / (total - maxH)
		}
		indicator := lipgloss.NewStyle().Foreground(lipgloss.Color("#555")).
			Render(fmt.Sprintf("  ─── %d/%d lines (%d%%) PgUp/PgDn ───", end, total, pct))
		sb.WriteString(indicator)
	}

	return sb.String()
}

func (m SearchModel) renderFooter() string {
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("#555"))
	return "\n" + dim.Render(" tab:mode  enter:search  PgUp/Dn:scroll  ctrl+r:reindex  esc:quit")
}

func (m SearchModel) renderIndexingStatus() string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFCC00"))
	if m.indexTotal > 0 {
		pct := float64(m.indexCurrent) / float64(m.indexTotal) * 100
		return style.Render(fmt.Sprintf("  Indexing... %d/%d (%.0f%%)", m.indexCurrent, m.indexTotal, pct))
	}
	return style.Render("  Indexing codebase...")
}

// ────────────── Placeholder / mode helpers ──────────────

func (m *SearchModel) updatePlaceholder() {
	switch m.mode {
	case search.ModeSymbol:
		m.searchInput.Placeholder = "Search symbols, functions, classes..."
	case search.ModeDiff:
		m.searchInput.Placeholder = "What changed?"
	case search.ModeArch:
		m.searchInput.Placeholder = "Architecture query..."
	case search.ModeImpact:
		m.searchInput.Placeholder = "Impact of changes..."
	case search.ModeCustom:
		m.searchInput.Placeholder = "Ask anything..."
	}
}

func (m SearchModel) modeToString(mode int) string {
	switch search.Mode(mode) {
	case search.ModeSymbol:
		return "Sym"
	case search.ModeDiff:
		return "Dif"
	case search.ModeArch:
		return "Arc"
	case search.ModeImpact:
		return "Imp"
	default:
		return "Cst"
	}
}

// ────────────── Commands ──────────────

func (m SearchModel) submitQuery() tea.Cmd {
	w := m.width
	if w == 0 {
		w = 80
	}
	root := m.rootPath
	q := m.searchInput.Value()
	mode := m.mode
	base := m.baseBranch
	target := m.targetBranch

	return func() tea.Msg {
		ctx := context.Background()
		gitCtx := search.GitContext{BaseBranch: base, TargetBranch: target}
		if mode == search.ModeDiff || mode == search.ModeImpact {
			gitCtx.ChangedFiles = getWorkingDirChanges(root)
		}
		resp, err := m.agent.QueryWithWidth(ctx, mode, q, gitCtx, w)
		return queryResultMsg{response: resp, err: err}
	}
}

func (m SearchModel) doIndex() tea.Cmd {
	return func() tea.Msg {
		err := m.agent.IndexAll(func(c, t int) {})
		return indexDoneMsg{err: err}
	}
}

func (m SearchModel) runDefaultQuery() tea.Cmd {
	w := m.width
	if w == 0 {
		w = 80
	}
	root := m.rootPath
	mode := m.mode
	base := m.baseBranch
	target := m.targetBranch

	return func() tea.Msg {
		ctx := context.Background()
		gitCtx := search.GitContext{BaseBranch: base, TargetBranch: target}

		if mode == search.ModeDiff || mode == search.ModeImpact {
			gitCtx.ChangedFiles = getWorkingDirChanges(root)
		}

		queryMode := search.ModeArch
		if mode == search.ModeDiff || mode == search.ModeImpact {
			queryMode = search.ModeDiff
		}

		resp, err := m.agent.QueryWithWidth(ctx, queryMode, "", gitCtx, w)
		return queryResultMsg{response: resp, err: err}
	}
}

// ────────────── Git helpers ──────────────

func getWorkingDirChanges(rootPath string) []string {
	var files []string
	seen := make(map[string]bool)
	for _, f := range runGitCommand(rootPath, "diff", "--name-only", "--cached") {
		if f != "" && !seen[f] {
			files = append(files, f)
			seen[f] = true
		}
	}
	for _, f := range runGitCommand(rootPath, "diff", "--name-only") {
		if f != "" && !seen[f] {
			files = append(files, f)
			seen[f] = true
		}
	}
	return files
}

func runGitCommand(rootPath string, args ...string) []string {
	cmd := exec.Command("git", args...)
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
	return lines
}

// ────────────── Messages ──────────────

type indexStartMsg struct{}
type indexProgressMsg struct{ current, total int }
type indexDoneMsg struct{ err error }
type queryResultMsg struct {
	response *search.Response
	err      error
}
type loadDefaultMsg struct{}

// ────────────── Utilities ──────────────

func sourcesToStrings(sources []search.Source) []string {
	result := make([]string, len(sources))
	for i, s := range sources {
		result[i] = s.FilePath
	}
	return result
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
