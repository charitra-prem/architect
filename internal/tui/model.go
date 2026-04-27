package tui

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/chati/architect/internal/ai"
	"github.com/chati/architect/internal/analysis"
	"github.com/chati/architect/internal/claude"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/ipc"
	"github.com/chati/architect/internal/model"
	"github.com/chati/architect/internal/session"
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
	GraphView      // Graph topology view
	BlastRadiusView // Impact blast radius view
	AIView         // AI analysis view
	SessionView    // Claude session management view
)

// DiffGrouping represents how to group changes in diff view
type DiffGrouping int

const (
	DiffByDomain DiffGrouping = iota
	DiffByLayer
	DiffByFlow
	DiffByTimeline // Timeline mode
)

// LineItem represents what a line in the TUI corresponds to
type LineItem struct {
	Type      string // "domain", "component", "file", "hidden", "truncated", etc.
	Domain    string
	Component string
	File      string  // File path (for file type)
	Score     float64 // Relevance score (for file type in flow view)
	Reasoning string  // Why the file is relevant
}

// Model is the bubbletea model for the TUI
type Model struct {
	system   *model.System
	index    *index.Index
	diff     *git.DiffResult
	analysis *claude.DiffAnalysis

	// AI analysis (new)
	aiAnalysis        *AIAnalysis
	aiAnalysisLoading bool

	// Relevance scoring for flow-based file filtering
	relevanceScorer *ai.RelevanceScorer
	relevanceCache  map[string][]ai.FileRelevance // Cache: flowStep -> scored files
	hiddenExpanded  map[string]bool               // Track expanded "hidden files" sections

	currentView     ViewType
	diffGrouping    DiffGrouping // How to group changes in diff view
	showAnalysis    bool         // Show semantic analysis view vs raw diff
	analysisLoading bool         // Analysis is being generated
	analysisStale   bool         // Analysis needs refresh
	width           int
	height          int

	// State for expand/collapse
	expandedDomains    map[string]bool
	expandedComponents map[string]bool

	// Cursor position and line mapping
	cursor  int
	lineMap []LineItem // Maps line number to what it represents

	// Viewport for virtualized scrolling
	viewportOffset int // First visible line in scrollable content

	// Matrix view navigation
	matrixRow int // Current row in matrix view
	matrixCol int // Current column in matrix view

	// Graph view state
	graphView GraphViewState

	// Blast radius view state
	blastRadiusModel *BlastRadiusModel

	// Session management
	sessionManager  *session.Manager
	sessions        []*session.Session
	selectedSession int // Index of selected session in session view

	// Session creation form
	sessionForm     *SessionForm
	showSessionForm bool
	sessionCreating bool // True while creating session

	// Key bindings
	keys keyMap

	// Root path
	rootPath string

	// IPC client for real-time updates
	ipcClient *ipc.Client

	err error
}

type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Expand  key.Binding
	Quit    key.Binding
	Refresh key.Binding
	Domain  key.Binding
	Layer   key.Binding
	Flow    key.Binding
	Diff    key.Binding
	Matrix  key.Binding
	Files   key.Binding
	Graph       key.Binding
	BlastRadius key.Binding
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
		key.WithKeys("7"),
		key.WithHelp("7", "files view"),
	),
	Graph: key.NewBinding(
		key.WithKeys("g", "6"),
		key.WithHelp("g/6", "graph view"),
	),
	BlastRadius: key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "blast radius"),
	),
}

// NewModel creates a new TUI model
func NewModel(rootPath string) Model {
	// Load data synchronously - simpler and works
	system, _ := model.LoadSystem(rootPath)
	idx, _ := index.LoadIndex(rootPath)

	// Get ignore patterns from system
	var ignorePatterns []string
	if system != nil {
		ignorePatterns = system.Ignore
	}
	diff, _ := git.GetDiffWithIgnore(rootPath, "main", "HEAD", idx, ignorePatterns)

	// Data directory for session persistence
	dataDir := rootPath + "/.architect"

	// Initialize session manager
	sessionMgr := session.NewManager(rootPath, dataDir, system, idx)
	sessionMgr.Load() // Load existing sessions

	// Initialize relevance scorer for flow-based file filtering
	relevanceScorer, _ := ai.NewRelevanceScorer(dataDir)

	// Initialize blast radius model
	blastModel := NewBlastRadiusModel(analysis.NewImpactAnalyzer(system, idx))

	m := Model{
		system:             system,
		index:              idx,
		diff:               diff,
		currentView:        DiffView,
		showAnalysis:       false, // Start with raw diff, not analysis
		expandedDomains:    make(map[string]bool),
		expandedComponents: make(map[string]bool),
		relevanceCache:     make(map[string][]ai.FileRelevance),
		hiddenExpanded:     make(map[string]bool),
		relevanceScorer:    relevanceScorer,
		keys:               keys,
		rootPath:           rootPath,
		blastRadiusModel:   blastModel,
		sessionManager:     sessionMgr,
		sessions:           sessionMgr.ListSessions(),
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return nil // Data already loaded
}

// loadDataCmd loads data directly (no daemon needed)
func loadDataCmd(rootPath string) tea.Cmd {
	return func() tea.Msg {
		// Load directly (skip daemon for now - simpler)
		system, _ := model.LoadSystem(rootPath)
		idx, _ := index.LoadIndex(rootPath)

		// Get ignore patterns from system
		var ignorePatterns []string
		if system != nil {
			ignorePatterns = system.Ignore
		}
		diff, _ := git.GetDiffWithIgnore(rootPath, "main", "HEAD", idx, ignorePatterns)

		return connectedMsg{
			client: nil,
			system: system,
			index:  idx,
			diff:   diff,
		}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Handle session form input when form is shown
		if m.showSessionForm && m.sessionForm != nil {
			return m.handleSessionFormKey(msg)
		}

		// Handle blast radius view keys
		if m.currentView == BlastRadiusView && m.blastRadiusModel != nil {
			done, refresh := m.blastRadiusModel.HandleKey(msg.String())
			if done {
				// Return to previous view (diff view)
				m.currentView = DiffView
				return m, nil
			}
			if refresh && m.blastRadiusModel.Result != nil {
				// Re-analyze with current settings
				source := m.blastRadiusModel.Result.SourceComponent
				if source != "" {
					m.blastRadiusModel.SetSourceComponent(source)
				}
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.Up):
			// Matrix view uses grid navigation
			if m.currentView == MatrixView {
				m = m.moveMatrixCursor("up")
				return m, nil
			}
			// Graph view uses its own navigation
			if m.currentView == GraphView {
				m = m.moveGraphCursor("up")
				return m, nil
			}
			// Blast radius view has its own navigation
			if m.currentView == BlastRadiusView && m.blastRadiusModel != nil {
				m.blastRadiusModel.MoveCursor(-1)
				return m, nil
			}
			// Session view uses its own navigation
			if m.currentView == SessionView {
				m = m.moveSessionCursor("up")
				return m, nil
			}
			// Move up, skipping non-selectable lines
			for i := m.cursor - 1; i >= 0; i-- {
				if i < len(m.lineMap) {
					item := m.lineMap[i]
					if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
						m.cursor = i
						m.adjustViewport()
						break
					}
				}
			}
			return m, nil

		case key.Matches(msg, m.keys.Down):
			// Matrix view uses grid navigation
			if m.currentView == MatrixView {
				m = m.moveMatrixCursor("down")
				return m, nil
			}
			// Graph view uses its own navigation
			if m.currentView == GraphView {
				m = m.moveGraphCursor("down")
				return m, nil
			}
			// Blast radius view has its own navigation
			if m.currentView == BlastRadiusView && m.blastRadiusModel != nil {
				m.blastRadiusModel.MoveCursor(1)
				return m, nil
			}
			// Session view uses its own navigation
			if m.currentView == SessionView {
				m = m.moveSessionCursor("down")
				return m, nil
			}
			// Move down, skipping non-selectable lines (skip header, footer, empty, description)
			for i := m.cursor + 1; i < len(m.lineMap); i++ {
				item := m.lineMap[i]
				if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
					m.cursor = i
					m.adjustViewport()
					break
				}
			}
			return m, nil

		// Handle left/right for matrix view
		case msg.String() == "left" || msg.String() == "h":
			if m.currentView == MatrixView {
				m = m.moveMatrixCursor("left")
				return m, nil
			}
			if m.currentView == GraphView {
				m = m.moveGraphCursor("left")
				return m, nil
			}
			return m, nil

		case msg.String() == "right" || msg.String() == "l":
			// In matrix view, l is for left/right navigation
			if m.currentView == MatrixView {
				m = m.moveMatrixCursor("right")
				return m, nil
			}
			// In graph view, l is for left/right navigation
			if m.currentView == GraphView {
				m = m.moveGraphCursor("right")
				return m, nil
			}
			// In diff view, l switches grouping
			if m.currentView == DiffView {
				m.diffGrouping = DiffByLayer
				m = m.rebuildLineMapForCurrentView(true)
				return m, nil
			}
			// Otherwise switch to LayerView
			m.currentView = LayerView
			m = m.rebuildLineMapForCurrentView(true)
			return m, nil

		case key.Matches(msg, m.keys.Expand):
			// Matrix view has its own expand behavior
			if m.currentView == MatrixView {
				m = m.expandMatrixCell()
				return m, nil
			}
			// Session view: enter starts/attaches to session
			if m.currentView == SessionView {
				sess := m.getSelectedSession()
				if sess != nil && m.sessionManager != nil {
					switch sess.Status {
					case session.StatusPending:
						// Start the session
						return m, startSessionCmd(m.sessionManager, sess.ID)
					case session.StatusWorking, session.StatusIdle, session.StatusPaused:
						// Attach to existing tmux session
						return m, attachSessionCmd(sess.TmuxSession)
					}
				}
				return m, nil
			}
			m = m.handleExpandCollapse()
			return m, nil

		case key.Matches(msg, m.keys.Refresh):
			// Reload data (works with or without daemon)
			return m, loadDataCmd(m.rootPath)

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

		case msg.String() == "t":
			// Toggle timeline mode in DiffView
			if m.currentView == DiffView {
				if m.diffGrouping == DiffByTimeline {
					m.diffGrouping = DiffByDomain // Toggle back to domain
				} else {
					m.diffGrouping = DiffByTimeline
				}
				m = m.rebuildLineMapForCurrentView(true)
				return m, nil
			}
			return m, nil

		case msg.String() == "+":
			// Zoom in for graph view
			if m.currentView == GraphView {
				m.zoomGraph(true)
				return m, nil
			}
			return m, nil

		case msg.String() == "-":
			// Zoom out for graph view
			if m.currentView == GraphView {
				m.zoomGraph(false)
				return m, nil
			}
			return m, nil

		case msg.String() == "s":
			// Toggle semantic analysis vs raw diff (only in DiffView)
			if m.currentView == DiffView {
				m.showAnalysis = !m.showAnalysis
				// Rebuild line map for the new view mode
				m = m.rebuildLineMapForCurrentView(true)
				if m.showAnalysis && m.analysis == nil && m.ipcClient != nil {
					// Fetch analysis when switching to analysis view
					return m, reloadAnalysis(m.ipcClient)
				}
				return m, nil
			}
			return m, nil

		case msg.String() == "a":
			// Trigger re-analysis (only in DiffView with analysis showing)
			if m.currentView == DiffView && m.showAnalysis && m.ipcClient != nil {
				m.analysisLoading = true
				return m, triggerAnalysis(m.ipcClient)
			}
			// In AI view, re-run AI analysis
			if m.currentView == AIView {
				m.aiAnalysisLoading = true
				m.aiAnalysis = &AIAnalysis{Loading: true}
				return m, runAIAnalysisCmd(m.diff, m.system)
			}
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

		case msg.String() == "6":
			m.currentView = GraphView
			m.initGraphView()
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

		case key.Matches(msg, m.keys.Graph):
			m.currentView = GraphView
			m.initGraphView()
			return m, nil

		case key.Matches(msg, m.keys.BlastRadius):
			// Show blast radius for selected component
			comp := m.getSelectedComponent()
			if comp != "" && m.blastRadiusModel != nil {
				m.blastRadiusModel.SetSourceComponent(comp)
			}
			m.currentView = BlastRadiusView
			return m, nil

		case msg.String() == "A": // Shift+A for AI view
			m.currentView = AIView
			if m.aiAnalysis == nil && !m.aiAnalysisLoading {
				m.aiAnalysisLoading = true
				return m, runAIAnalysisCmd(m.diff, m.system)
			}
			return m, nil

		case msg.String() == "S": // Shift+S for Session view
			m.currentView = SessionView
			m = m.rebuildLineMapForCurrentView(true)
			// Load sessions from manager if available
			if m.sessionManager != nil {
				m.sessions = m.sessionManager.ListSessions()
			}
			return m, nil

		case msg.String() == "n": // Create new session (in SessionView)
			if m.currentView == SessionView {
				form := NewSessionForm()
				m.sessionForm = &form
				m.showSessionForm = true
				return m, nil
			}
			return m, nil

		case msg.String() == "p": // Pause session (in SessionView)
			if m.currentView == SessionView && m.sessionManager != nil {
				sess := m.getSelectedSession()
				if sess != nil && (sess.Status == session.StatusWorking) {
					m.sessionManager.PauseSession(sess.ID)
					m.sessions = m.sessionManager.ListSessions()
				}
			}
			return m, nil

		case msg.String() == "c": // Send message to session (in SessionView)
			// TODO: Add message input form
			return m, nil

		case msg.String() == "K": // Kill session (Shift+K in SessionView)
			if m.currentView == SessionView && m.sessionManager != nil {
				sess := m.getSelectedSession()
				if sess != nil {
					m.sessionManager.KillSession(sess.ID, false)
					m.sessions = m.sessionManager.ListSessions()
				}
			}
			return m, nil
		}

	case connectedMsg:
		m.ipcClient = msg.client
		m.system = msg.system
		m.index = msg.index
		m.diff = msg.diff
		m.analysis = msg.analysis

		// Build initial line map (reset cursor)
		m = m.rebuildLineMapForCurrentView(true)

		// Only fetch analysis from daemon if connected
		if m.ipcClient != nil && m.currentView == DiffView && m.showAnalysis {
			return m, tea.Batch(tick(), reloadAnalysis(m.ipcClient))
		}

		// Start tick loop for updates (only if daemon connected)
		if m.ipcClient != nil {
			return m, tick()
		}
		return m, nil

	case tickMsg:
		// Reload state from daemon (only if connected)
		if m.ipcClient != nil {
			return m, reloadState(m.ipcClient)
		}
		return m, nil

	case stateUpdatedMsg:
		// Check if diff changed - if so, invalidate relevance cache
		diffChanged := m.diff == nil || msg.diff == nil || len(m.diff.Changes) != len(msg.diff.Changes)
		if diffChanged {
			m.relevanceCache = make(map[string][]ai.FileRelevance)
		}

		m.system = msg.system
		m.index = msg.index
		m.diff = msg.diff
		// Rebuild line map (preserve cursor position)
		m = m.rebuildLineMapForCurrentView(false)
		// Continue ticking
		return m, tick()

	case analysisUpdatedMsg:
		m.analysis = msg.analysis
		m.analysisLoading = msg.loading
		m.analysisStale = msg.stale
		// Rebuild line map if showing analysis view
		if m.currentView == DiffView && m.showAnalysis {
			m = m.rebuildLineMapForCurrentView(false)
		}
		return m, tick()

	case aiAnalysisDoneMsg:
		m.aiAnalysis = msg.analysis
		m.aiAnalysisLoading = false
		return m, nil

	case sessionCreatedMsg:
		m.sessionCreating = false
		if msg.err != nil {
			m.err = msg.err
		}
		// Refresh sessions list
		if m.sessionManager != nil {
			m.sessions = m.sessionManager.ListSessions()
		}
		return m, nil

	case sessionStartedMsg:
		if msg.err != nil {
			m.err = msg.err
		}
		// Refresh sessions list
		if m.sessionManager != nil {
			m.sessions = m.sessionManager.ListSessions()
		}
		return m, nil

	case errMsg:
		m.err = msg.err
		return m, nil
	}

	return m, nil
}

func (m Model) View() string {
	// Show session form overlay if active
	if m.showSessionForm && m.sessionForm != nil {
		return m.sessionForm.View()
	}

	switch m.currentView {
	case DomainView:
		return renderDomainView(m)
	case LayerView:
		return renderLayerView(m)
	case FlowView:
		return renderFlowView(m)
	case DiffView:
		// Show semantic analysis or raw diff
		if m.showAnalysis {
			return renderAnalysisView(m)
		}
		// Dispatch based on diff grouping mode
		switch m.diffGrouping {
		case DiffByDomain:
			return renderDiffView(m)
		case DiffByLayer:
			return renderDiffByLayer(m)
		case DiffByFlow:
			return renderDiffByFlow(m)
		case DiffByTimeline:
			return renderTimelineView(m)
		default:
			return renderDiffView(m)
		}
	case AIView:
		return RenderAIAnalysisView(m, m.aiAnalysis)
	case MatrixView:
		return renderMatrixView(m)
	case SessionView:
		return renderSessionView(m)
	case FilesView:
		return "Files View - Coming Soon"
	case GraphView:
		return renderGraphView(m)
	case BlastRadiusView:
		return m.renderBlastRadiusView()
	default:
		return "Unknown View"
	}
}

// Messages

type connectedMsg struct {
	client   *ipc.Client
	system   *model.System
	index    *index.Index
	diff     *git.DiffResult
	analysis *claude.DiffAnalysis
}

type stateUpdatedMsg struct {
	system *model.System
	index  *index.Index
	diff   *git.DiffResult
}

type analysisUpdatedMsg struct {
	analysis *claude.DiffAnalysis
	loading  bool
	stale    bool
}

type errMsg struct {
	err error
}

type tickMsg time.Time

type aiAnalysisDoneMsg struct {
	analysis *AIAnalysis
}

type sessionCreatedMsg struct {
	session *session.Session
	err     error
}

type sessionStartedMsg struct {
	session *session.Session
	err     error
}

// handleSessionFormKey handles key events when the session form is shown
func (m Model) handleSessionFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	keyStr := msg.String()

	switch keyStr {
	case "esc":
		// Cancel form
		m.showSessionForm = false
		m.sessionForm = nil
		return m, nil

	case "tab", "down":
		form := m.sessionForm.Update("tab")
		m.sessionForm = &form
		return m, nil

	case "shift+tab", "up":
		form := m.sessionForm.Update("shift+tab")
		m.sessionForm = &form
		return m, nil

	case "enter":
		// Check if on last field, then submit
		form := *m.sessionForm

		// Validate
		if err := form.Validate(); err != "" {
			form.SetError(err)
			m.sessionForm = &form
			return m, nil
		}

		// Get values and create session
		name, branch, task, components := form.GetValues()

		// Hide form and show creating state
		m.showSessionForm = false
		m.sessionCreating = true

		return m, createSessionCmd(m.sessionManager, name, branch, task, components)

	case "backspace", "ctrl+h":
		form := m.sessionForm.HandleBackspace()
		m.sessionForm = &form
		return m, nil

	default:
		// Handle character input
		if len(keyStr) == 1 {
			form := m.sessionForm.HandleRune(rune(keyStr[0]))
			m.sessionForm = &form
		}
		return m, nil
	}
}

// createSessionCmd creates a new session asynchronously
func createSessionCmd(mgr *session.Manager, name, branch, task string, components []string) tea.Cmd {
	return func() tea.Msg {
		if mgr == nil {
			return sessionCreatedMsg{err: fmt.Errorf("session manager not initialized")}
		}

		// Create the session (creates worktree)
		sess, err := mgr.CreateSession(name, branch, "main", task, components)
		if err != nil {
			return sessionCreatedMsg{err: err}
		}

		// Start the session in tmux
		if err := mgr.StartSession(sess.ID); err != nil {
			return sessionCreatedMsg{session: sess, err: err}
		}

		return sessionCreatedMsg{session: sess}
	}
}

// startSessionCmd starts a pending session
func startSessionCmd(mgr *session.Manager, sessionID string) tea.Cmd {
	return func() tea.Msg {
		if mgr == nil {
			return sessionStartedMsg{err: fmt.Errorf("session manager not initialized")}
		}

		sess, ok := mgr.GetSession(sessionID)
		if !ok {
			return sessionStartedMsg{err: fmt.Errorf("session not found")}
		}

		if err := mgr.StartSession(sessionID); err != nil {
			return sessionStartedMsg{session: sess, err: err}
		}

		return sessionStartedMsg{session: sess}
	}
}

// attachSessionCmd attaches to a tmux session (exits TUI temporarily)
func attachSessionCmd(tmuxSession string) tea.Cmd {
	return tea.ExecProcess(
		exec.Command("tmux", "attach-session", "-t", tmuxSession),
		func(err error) tea.Msg {
			if err != nil {
				return errMsg{err: err}
			}
			return nil
		},
	)
}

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

func (m *Model) SetSessions(sessions []*session.Session) {
	m.sessions = sessions
}

// adjustViewport ensures the cursor is visible within the viewport
func (m *Model) adjustViewport() {
	if m.height == 0 {
		return
	}

	// Reserve space for header (title + summary ~6 lines) and footer (1 line)
	headerSize := 6
	footerSize := 2
	viewportHeight := m.height - headerSize - footerSize
	if viewportHeight < 5 {
		viewportHeight = 5
	}

	// If cursor is above viewport, scroll up
	if m.cursor < m.viewportOffset+headerSize {
		m.viewportOffset = m.cursor - headerSize
		if m.viewportOffset < 0 {
			m.viewportOffset = 0
		}
	}

	// If cursor is below viewport, scroll down
	if m.cursor >= m.viewportOffset+headerSize+viewportHeight {
		m.viewportOffset = m.cursor - headerSize - viewportHeight + 1
	}

	// Clamp offset
	if m.viewportOffset < 0 {
		m.viewportOffset = 0
	}
}

// getVisibleLineRange returns the range of lines to render
func (m Model) getVisibleLineRange() (start, end int) {
	if m.height == 0 || len(m.lineMap) == 0 {
		return 0, len(m.lineMap)
	}

	headerSize := 6
	footerSize := 2
	viewportHeight := m.height - headerSize - footerSize
	if viewportHeight < 5 {
		viewportHeight = 5
	}

	start = m.viewportOffset
	end = start + viewportHeight + headerSize

	if start < 0 {
		start = 0
	}
	if end > len(m.lineMap) {
		end = len(m.lineMap)
	}

	return start, end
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

func reloadAnalysis(client *ipc.Client) tea.Cmd {
	return func() tea.Msg {
		result, err := client.GetAnalysis()
		if err != nil {
			return errMsg{err: err}
		}

		return analysisUpdatedMsg{
			analysis: result.Analysis,
			loading:  result.Loading,
			stale:    result.Stale,
		}
	}
}

func triggerAnalysis(client *ipc.Client) tea.Cmd {
	return func() tea.Msg {
		// Trigger analysis on the daemon
		if err := client.TriggerAnalysis(); err != nil {
			return errMsg{err: err}
		}

		// Return loading state
		return analysisUpdatedMsg{
			analysis: nil,
			loading:  true,
			stale:    false,
		}
	}
}

func runAIAnalysisCmd(diff *git.DiffResult, system *model.System) tea.Cmd {
	return func() tea.Msg {
		analysis := RunAIAnalysis(diff, system)
		return aiAnalysisDoneMsg{analysis: analysis}
	}
}

// getSelectedComponent returns the currently selected component based on cursor position
func (m Model) getSelectedComponent() string {
	if m.cursor >= len(m.lineMap) {
		return ""
	}

	item := m.lineMap[m.cursor]

	// If component is directly selected
	if item.Type == "component" && item.Component != "" {
		return item.Domain + "/" + item.Component
	}

	// If a file is selected, find its component
	if item.Type == "file" && item.File != "" {
		if m.index != nil {
			if fileInfo, ok := m.index.Files[item.File]; ok {
				return fileInfo.Domain + "/" + fileInfo.Component
			}
		}
	}

	// Try to find component from domain entry
	if item.Type == "domain" && item.Domain != "" {
		// Return first component in domain
		if domain, ok := m.system.Domains[item.Domain]; ok {
			for compName := range domain.Components {
				return item.Domain + "/" + compName
			}
		}
	}

	return ""
}

// renderBlastRadiusView renders the blast radius view
func (m Model) renderBlastRadiusView() string {
	if m.blastRadiusModel == nil {
		return "Blast radius analysis not initialized"
	}
	return m.blastRadiusModel.Render(m.width, m.height)
}
