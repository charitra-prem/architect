package daemon

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/chati/architect/internal/claude"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/ipc"
	"github.com/chati/architect/internal/model"
	"github.com/chati/architect/internal/state"
)

// Daemon is the main daemon process
type Daemon struct {
	rootDir string
	pidFile string

	state    *state.Store
	watcher  *Watcher
	ipc      *ipc.Server
	analyzer *claude.Analyzer
	events   chan Event

	ctx    context.Context
	cancel context.CancelFunc
}

// New creates a new daemon instance
func New(rootDir string) (*Daemon, error) {
	// Validate root directory
	if _, err := os.Stat(rootDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("root directory does not exist: %s", rootDir)
	}

	// Check for .architect directory
	architectDir := filepath.Join(rootDir, ".architect")
	if _, err := os.Stat(architectDir); os.IsNotExist(err) {
		return nil, fmt.Errorf(".architect/ directory not found. Run 'architect init' first")
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Daemon{
		rootDir:  rootDir,
		pidFile:  filepath.Join(architectDir, "daemon.pid"),
		state:    state.NewStore(rootDir),
		analyzer: claude.NewAnalyzer(rootDir),
		events:   make(chan Event, 100),
		ctx:      ctx,
		cancel:   cancel,
	}, nil
}

// Start starts the daemon
func (d *Daemon) Start() error {
	log.Printf("Starting Architect daemon for %s", d.rootDir)

	// Check if already running
	if d.isRunning() {
		return fmt.Errorf("daemon is already running (PID file exists)")
	}

	// Load system.yaml
	systemPath := filepath.Join(d.rootDir, ".architect", "system.yaml")
	sys, err := model.LoadSystem(systemPath)
	if err != nil {
		return fmt.Errorf("failed to load system: %w", err)
	}
	d.state.LoadSystem(sys)
	log.Printf("Loaded system: %s", sys.Project.Name)

	// Load index.json
	indexPath := filepath.Join(d.rootDir, ".architect", "index.json")
	idx, err := index.LoadIndex(indexPath)
	if err != nil {
		return fmt.Errorf("failed to load index: %w\nHint: Run 'architect index' first", err)
	}
	d.state.LoadIndex(idx)
	log.Printf("Loaded index: %d files", len(idx.Files))

	// Calculate initial diff
	if err := d.state.UpdateDiff(); err != nil {
		log.Printf("Warning: failed to calculate initial diff: %v", err)
	} else {
		diff := d.state.GetDiff()
		if diff != nil {
			log.Printf("Calculated diff: %d files changed", len(diff.Changes))
		}
	}

	// Start file watcher
	watcher, err := NewWatcher(d.rootDir, d.state, d.events)
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}
	d.watcher = watcher

	if err := d.watcher.Start(); err != nil {
		return fmt.Errorf("failed to start watcher: %w", err)
	}

	// Start IPC server
	socketPath := filepath.Join(d.rootDir, ".architect", "daemon.sock")
	ipcServer, err := ipc.NewServer(socketPath, d.state)
	if err != nil {
		return fmt.Errorf("failed to create IPC server: %w", err)
	}
	d.ipc = ipcServer

	// Set analysis trigger callback
	d.ipc.SetAnalysisTrigger(func(force bool) {
		d.TriggerAnalysis(force)
	})

	if err := d.ipc.Start(); err != nil {
		return fmt.Errorf("failed to start IPC server: %w", err)
	}

	// Write PID file
	if err := d.writePIDFile(); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}

	log.Println("Daemon started successfully")

	// Run event loop
	go d.eventLoop()

	return nil
}

// Stop stops the daemon
func (d *Daemon) Stop() error {
	log.Println("Stopping daemon...")

	d.cancel()

	if d.watcher != nil {
		d.watcher.Stop()
	}

	if d.ipc != nil {
		d.ipc.Stop()
	}

	// Remove PID file
	os.Remove(d.pidFile)

	log.Println("Daemon stopped")
	return nil
}

// Wait waits for the daemon to finish
func (d *Daemon) Wait() {
	<-d.ctx.Done()
}

// eventLoop processes daemon events
func (d *Daemon) eventLoop() {
	for {
		select {
		case <-d.ctx.Done():
			return

		case event := <-d.events:
			d.handleEvent(event)
		}
	}
}

func (d *Daemon) handleEvent(event Event) {
	switch event.Type {
	case EventFileChanged:
		data := event.Data.(FileChangedEventData)
		log.Printf("File changed: %s", data.Path)

		// Recalculate diff
		if err := d.state.UpdateDiff(); err != nil {
			log.Printf("Error updating diff: %v", err)
		}

		// Invalidate analysis if diff changed
		if d.state.IsAnalysisStale() {
			d.state.InvalidateAnalysis()
		}

		// Broadcast to connected clients
		if d.ipc != nil {
			d.ipc.BroadcastFileChanged(data.Path)
		}

	case EventIndexUpdated:
		data := event.Data.(IndexUpdatedEventData)
		log.Printf("Index updated: %d files changed", data.FilesChanged)

		// Recalculate diff after index update
		if err := d.state.UpdateDiff(); err != nil {
			log.Printf("Error updating diff: %v", err)
		}

		// Invalidate analysis
		d.state.InvalidateAnalysis()

	case EventShutdown:
		log.Println("Shutdown event received")
		d.cancel()
	}
}

// TriggerAnalysis triggers diff analysis in the background
func (d *Daemon) TriggerAnalysis(forceRefresh bool) {
	if d.state.IsAnalysisLoading() {
		log.Println("Analysis already in progress")
		return
	}

	diff := d.state.GetDiff()
	if diff == nil || len(diff.Changes) == 0 {
		log.Println("No diff to analyze")
		return
	}

	d.state.SetAnalysisLoading(true)

	go func() {
		defer d.state.SetAnalysisLoading(false)

		log.Println("Starting diff analysis...")
		analysis, err := d.analyzer.AnalyzeDiff(d.ctx, diff, d.state.GetSystem(), forceRefresh)
		if err != nil {
			log.Printf("Analysis failed: %v", err)
			return
		}

		d.state.SetAnalysis(analysis)
		log.Printf("Analysis complete: %d domains analyzed", len(analysis.DomainAnalyses))

		// Broadcast analysis update
		if d.ipc != nil {
			d.ipc.BroadcastAnalysisUpdated()
		}
	}()
}

// GetAnalyzer returns the analyzer instance
func (d *Daemon) GetAnalyzer() *claude.Analyzer {
	return d.analyzer
}

func (d *Daemon) isRunning() bool {
	_, err := os.Stat(d.pidFile)
	return err == nil
}

func (d *Daemon) writePIDFile() error {
	pid := os.Getpid()
	return os.WriteFile(d.pidFile, []byte(strconv.Itoa(pid)), 0644)
}

// ReadPIDFile reads the PID from the PID file
func ReadPIDFile(rootDir string) (int, error) {
	pidFile := filepath.Join(rootDir, ".architect", "daemon.pid")
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, err
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil {
		return 0, fmt.Errorf("invalid PID file: %w", err)
	}

	return pid, nil
}
