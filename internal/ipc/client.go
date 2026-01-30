package ipc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"sync"

	"github.com/chati/architect/internal/claude"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
	"github.com/chati/architect/pkg/protocol"
)

// Client is an IPC client for connecting to the daemon
type Client struct {
	conn   net.Conn
	rootDir string

	mu            sync.RWMutex
	nextID        int
	pending       map[int]chan *protocol.Response
	subscriptions map[string][]func(interface{})

	closeCh chan struct{}
	done    chan struct{}
}

// ConnectClient connects to the daemon IPC server
func ConnectClient(rootDir string) (*Client, error) {
	socketPath := filepath.Join(rootDir, ".architect", "daemon.sock")

	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to daemon: %w\nIs the daemon running? Try: architect daemon start", err)
	}


	c := &Client{
		conn:          conn,
		rootDir:       rootDir,
		pending:       make(map[int]chan *protocol.Response),
		subscriptions: make(map[string][]func(interface{})),
		closeCh:       make(chan struct{}),
		done:          make(chan struct{}),
	}

	// Start reader goroutine
	go c.readLoop()

	return c, nil
}

// GetState gets the current system state, index, and diff
func (c *Client) GetState() (*model.System, *index.Index, *git.DiffResult, error) {
	req := protocol.Request{
		JSONRPC: "2.0",
		ID:      c.nextRequestID(),
		Method:  "getState",
	}

	resp, err := c.sendRequest(req)
	if err != nil {
		return nil, nil, nil, err
	}

	if resp.Error != nil {
		return nil, nil, nil, fmt.Errorf("server error: %s", resp.Error.Message)
	}

	// Parse result
	resultBytes, err := json.Marshal(resp.Result)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to marshal result: %w", err)
	}

	var stateResult struct {
		System *model.System    `json:"system"`
		Index  *index.Index     `json:"index"`
		Diff   *git.DiffResult  `json:"diff"`
	}

	if err := json.Unmarshal(resultBytes, &stateResult); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to unmarshal result: %w", err)
	}

	return stateResult.System, stateResult.Index, stateResult.Diff, nil
}

// AnalysisResult holds the analysis state from the daemon
type AnalysisResult struct {
	Analysis *claude.DiffAnalysis `json:"analysis"`
	Loading  bool                 `json:"loading"`
	Stale    bool                 `json:"stale"`
}

// GetAnalysis gets the current analysis state
func (c *Client) GetAnalysis() (*AnalysisResult, error) {
	req := protocol.Request{
		JSONRPC: "2.0",
		ID:      c.nextRequestID(),
		Method:  "getAnalysis",
	}

	resp, err := c.sendRequest(req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("server error: %s", resp.Error.Message)
	}

	// Parse result
	resultBytes, err := json.Marshal(resp.Result)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}

	var result AnalysisResult
	if err := json.Unmarshal(resultBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %w", err)
	}

	return &result, nil
}

// TriggerAnalysis requests the daemon to run analysis
func (c *Client) TriggerAnalysis() error {
	req := protocol.Request{
		JSONRPC: "2.0",
		ID:      c.nextRequestID(),
		Method:  "triggerAnalysis",
	}

	resp, err := c.sendRequest(req)
	if err != nil {
		return err
	}

	if resp.Error != nil {
		return fmt.Errorf("server error: %s", resp.Error.Message)
	}

	return nil
}

// Subscribe subscribes to events from the daemon
func (c *Client) Subscribe(events []string, callback func(string, interface{})) error {
	// Send subscribe request
	req := protocol.Request{
		JSONRPC: "2.0",
		ID:      c.nextRequestID(),
		Method:  "subscribe",
		Params: protocol.SubscribeParams{
			Events: events,
		},
	}

	resp, err := c.sendRequest(req)
	if err != nil {
		return err
	}

	if resp.Error != nil {
		return fmt.Errorf("subscribe error: %s", resp.Error.Message)
	}

	// Register callback
	c.mu.Lock()
	for _, event := range events {
		c.subscriptions[event] = append(c.subscriptions[event], func(params interface{}) {
			callback(event, params)
		})
	}
	c.mu.Unlock()

	return nil
}

// Close closes the client connection
func (c *Client) Close() error {
	close(c.closeCh)
	<-c.done
	return c.conn.Close()
}

// sendRequest sends a request and waits for response
func (c *Client) sendRequest(req protocol.Request) (*protocol.Response, error) {
	respCh := make(chan *protocol.Response, 1)

	// Register pending request
	id := req.ID.(int)
	c.mu.Lock()
	c.pending[id] = respCh
	c.mu.Unlock()

	// Send request
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	data = append(data, '\n')
	if _, err := c.conn.Write(data); err != nil {
		return nil, fmt.Errorf("failed to write request: %w", err)
	}

	// Wait for response
	resp := <-respCh
	return resp, nil
}

// readLoop reads messages from the server
func (c *Client) readLoop() {
	defer func() {
		close(c.done)
	}()

	scanner := bufio.NewScanner(c.conn)
	// Increase buffer size to 10MB to handle large responses
	buf := make([]byte, 0, 64*1024) // initial size
	scanner.Buffer(buf, 10*1024*1024) // max 10MB
	for scanner.Scan() {
		select {
		case <-c.closeCh:
			return
		default:
		}

		line := scanner.Text()
		if line == "" {
			continue
		}


		// Try to parse as response first
		var resp protocol.Response
		if err := json.Unmarshal([]byte(line), &resp); err == nil && resp.ID != nil {
			// It's a response to a request
			c.handleResponse(&resp)
			continue
		}

		// Try to parse as notification
		var notif protocol.Notification
		if err := json.Unmarshal([]byte(line), &notif); err == nil {
			c.handleNotification(&notif)
		}
	}

	if err := scanner.Err(); err != nil {
	} else {
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// handleResponse handles a response message
func (c *Client) handleResponse(resp *protocol.Response) {
	id, ok := resp.ID.(float64) // JSON numbers are float64
	if !ok {
		return
	}

	c.mu.Lock()
	respCh, exists := c.pending[int(id)]
	if exists {
		delete(c.pending, int(id))
	}
	c.mu.Unlock()

	if exists {
		respCh <- resp
	}
}

// handleNotification handles a notification message
func (c *Client) handleNotification(notif *protocol.Notification) {
	c.mu.RLock()
	callbacks := c.subscriptions[notif.Method]
	c.mu.RUnlock()

	for _, callback := range callbacks {
		callback(notif.Params)
	}
}

// nextRequestID generates the next request ID
func (c *Client) nextRequestID() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	return c.nextID
}
