package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/ipc"
	"github.com/chati/architect/internal/model"
)

// ViewType represents the current view mode
type ViewType int

const (
	DomainView ViewType = iota
	LayerView
	FlowView
	DiffView
	MatrixView
	FilesView
)

// DiffGrouping represents how to group changes in diff view
type DiffGrouping int

const (
	DiffByDomain DiffGrouping = iota
	DiffByLayer
	DiffByFlow
)

// LineItem represents what a line in the TUI corresponds to
type LineItem struct {
	Type      string // "domain", "component", "file", etc.
	Domain    string
	Component string
	File      string // File path (for file type)
}

// Model is the bubbletea model for the TUI
type Model struct {
	system *model.System
	index  *index.Index
	diff   *git.DiffResult

	currentView  ViewType
	diffGrouping DiffGrouping // How to group changes in diff view
	width        int
	height       int

	// State for expand/collapse
	expandedDomains    map[string]bool
	expandedComponents map[string]bool

	// Cursor position and line mapping
	cursor  int
	lineMap []LineItem // Maps line number to what it represents

	// Key bindings
	keys keyMap

	// Root path
	rootPath string

	// IPC client for real-time updates
	ipcClient *ipc.Client

	err error
}

type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	Expand   key.Binding
	Quit     key.Binding
	Refresh  key.Binding
	Domain   key.Binding
	Layer    key.Binding
	Flow     key.Binding
	Diff     key.Binding
	Matrix   key.Binding
	Files    key.Binding
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Expand: key.NewBinding(
		key.WithKeys("enter", " "),
		key.WithHelp("enter/space", "expand/collapse"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
	Domain: key.NewBinding(
		key.WithKeys("1", "d"),
		key.WithHelp("1/d", "domain view"),
	),
	Layer: key.NewBinding(
		key.WithKeys("2", "l"),
		key.WithHelp("2/l", "layer view"),
	),
	Flow: key.NewBinding(
		key.WithKeys("3", "f"),
		key.WithHelp("3/f", "flow view"),
	),
	Diff: key.NewBinding(
		key.WithKeys("4", "D"),
		key.WithHelp("4/D", "diff view"),
	),
	Matrix: key.NewBinding(
		key.WithKeys("5", "m"),
		key.WithHelp("5/m", "matrix view"),
	),
	Files: key.NewBinding(
		key.WithKeys("6"),
		key.WithHelp("6", "files view"),
	),
}

// NewModel creates a new TUI model
func NewModel(rootPath string) Model {
	return Model{
		currentView:        DiffView, // Start with diff view (the main goal)
		expandedDomains:    make(map[string]bool),
		expandedComponents: make(map[string]bool),
		keys:               keys,
		rootPath:           rootPath,
	}
}

func (m Model) Init() tea.Cmd {
	return connectToDaemon(m.rootPath)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.Up):
			// Move up, skipping non-selectable lines
			for i := m.cursor - 1; i >= 0; i-- {
				if i < len(m.lineMap) {
					item := m.lineMap[i]
					if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
						m.cursor = i
						break
					}
				}
			}
			return m, nil

		case key.Matches(msg, m.keys.Down):
			// Move down, skipping non-selectable lines (skip header, footer, empty, description)
			for i := m.cursor + 1; i < len(m.lineMap); i++ {
				item := m.lineMap[i]
				if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
					m.cursor = i
					break
				}
			}
			return m, nil

		case key.Matches(msg, m.keys.Expand):
			m = m.handleExpandCollapse()
			return m, nil

		case key.Matches(msg, m.keys.Refresh):
			if m.ipcClient != nil {
				return m, reloadState(m.ipcClient)
			}
			return m, nil

		// When in DiffView, d/l/f switch diff sub-modes instead of views
		case msg.String() == "d":
			if m.currentView == DiffView {
				// Switch diff grouping mode
				m.diffGrouping = DiffByDomain
				m = m.rebuildLineMapForCurrentView(true)
				return m, nil
			}
			// Otherwise switch to DomainView
			m.currentView = DomainView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		case msg.String() == "l":
			if m.currentView == DiffView {
				// Switch diff grouping mode
				m.diffGrouping = DiffByLayer
				m = m.rebuildLineMapForCurrentView(true)
				return m, nil
			}
			// Otherwise switch to LayerView
			m.currentView = LayerView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		case msg.String() == "f":
			if m.currentView == DiffView {
				// Switch diff grouping mode
				m.diffGrouping = DiffByFlow
				m = m.rebuildLineMapForCurrentView(true)
				return m, nil
			}
			// Otherwise switch to FlowView
			m.currentView = FlowView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		// Number keys always switch views
		case msg.String() == "1":
			m.currentView = DomainView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		case msg.String() == "2":
			m.currentView = LayerView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		case msg.String() == "3":
			m.currentView = FlowView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		case key.Matches(msg, m.keys.Diff):
			m.currentView = DiffView
			m.diffGrouping = DiffByDomain // Default to domain grouping
			m = m.rebuildLineMapForCurrentView(true)
			if m.ipcClient != nil {
				return m, reloadState(m.ipcClient)
			}
			return m, nil

		case key.Matches(msg, m.keys.Matrix):
			m.currentView = MatrixView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		case key.Matches(msg, m.keys.Files):
			m.currentView = FilesView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil
		}

	case connectedMsg:
		m.ipcClient = msg.client
		m.system = msg.system
		m.index = msg.index
		m.diff = msg.diff

		// Build initial line map (reset cursor)
		m = m.rebuildLineMapForCurrentView(true)

		// Start tick loop for updates
		return m, tick()

	case tickMsg:
		// Reload state from daemon
		if m.ipcClient != nil {
			return m, reloadState(m.ipcClient)
		}
		return m, tick()

	case stateUpdatedMsg:
		m.system = msg.system
		m.index = msg.index
		m.diff = msg.diff
		// Rebuild line map (preserve cursor position)
		m = m.rebuildLineMapForCurrentView(false)
		// Continue ticking
		return m, tick()

	case errMsg:
		m.err = msg.err
		return m, nil
	}

	return m, nil
}

func (m Model) View() string {
	switch m.currentView {
	case DomainView:
		return renderDomainView(m)
	case LayerView:
		return renderLayerView(m)
	case FlowView:
		return renderFlowView(m)
	case DiffView:
		// Dispatch based on diff grouping mode
		switch m.diffGrouping {
		case DiffByDomain:
			return renderDiffView(m)
		case DiffByLayer:
			return renderDiffByLayer(m)
		case DiffByFlow:
			return renderDiffByFlow(m)
		default:
			return renderDiffView(m)
		}
	case MatrixView:
		return "Matrix View - Coming Soon"
	case FilesView:
		return "Files View - Coming Soon"
	default:
		return "Unknown View"
	}
}

// Messages

type connectedMsg struct {
	client *ipc.Client
	system *model.System
	index  *index.Index
	diff   *git.DiffResult
}

type stateUpdatedMsg struct {
	system *model.System
	index  *index.Index
	diff   *git.DiffResult
}

type errMsg struct {
	err error
}

type tickMsg time.Time

// Commands

// Test helpers
func (m *Model) SetTestData(system *model.System, index *index.Index, diff *git.DiffResult) {
	m.system = system
	m.index = index
	m.diff = diff
}

func (m *Model) SetCursor(cursor int) {
	m.cursor = cursor
}

func (m Model) GetCursor() int {
	return m.cursor
}

func (m Model) GetLineMapLength() int {
	return len(m.lineMap)
}

func (m Model) GetLineMapItem(i int) LineItem {
	if i < 0 || i >= len(m.lineMap) {
		return LineItem{}
	}
	return m.lineMap[i]
}

func (m Model) RebuildLineMapForDomain() Model {
	return m.rebuildLineMapForDomain(true)
}

func (m *Model) SetCurrentView(view ViewType) {
	m.currentView = view
}

func (m Model) RebuildForCurrentView(resetCursor bool) Model {
	return m.rebuildLineMapForCurrentView(resetCursor)
}

func (m Model) HandleExpandCollapse() Model {
	return m.handleExpandCollapse()
}

func (m Model) RenderView() string {
	return m.View()
}

func (m *Model) ExpandDomain(domain string) {
	m.expandedDomains[domain] = true
}

func (m *Model) ExpandComponent(domain, component string) {
	key := domain + "/" + component
	m.expandedComponents[key] = true
}

func (m Model) SetDiffGrouping(grouping DiffGrouping) Model {
	m.diffGrouping = grouping
	return m
}

func (m Model) IsDomainExpanded(domain string) bool {
	return m.expandedDomains[domain]
}

func connectToDaemon(rootPath string) tea.Cmd {
	return func() tea.Msg {
		client, err := ipc.ConnectClient(rootPath)
		if err != nil {
			return errMsg{err: err}
		}

		// Get initial state
		system, index, diff, err := client.GetState()
		if err != nil {
			return errMsg{err: err}
		}

		return connectedMsg{
			client: client,
			system: system,
			index:  index,
			diff:   diff,
		}
	}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func reloadState(client *ipc.Client) tea.Cmd {
	return func() tea.Msg {
		system, index, diff, err := client.GetState()
		if err != nil {
			return errMsg{err: err}
		}

		return stateUpdatedMsg{
			system: system,
			index:  index,
			diff:   diff,
		}
	}
}
