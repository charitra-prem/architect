package ipc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"sync"

	"github.com/chati/architect/internal/state"
	"github.com/chati/architect/pkg/protocol"
)

// AnalysisTriggerFunc is called when a client requests analysis
type AnalysisTriggerFunc func(force bool)

// Server is the IPC server
type Server struct {
	socketPath string
	state      *state.Store
	listener   net.Listener

	mu      sync.RWMutex
	clients map[net.Conn]*ConnectedClient

	analysisTrigger AnalysisTriggerFunc

	stopCh chan struct{}
}

// ConnectedClient represents a connected client
type ConnectedClient struct {
	conn          net.Conn
	subscriptions map[string]bool
}

// NewServer creates a new IPC server
func NewServer(socketPath string, state *state.Store) (*Server, error) {
	// Remove existing socket file
	os.Remove(socketPath)

	return &Server{
		socketPath: socketPath,
		state:      state,
		clients:    make(map[net.Conn]*ConnectedClient),
		stopCh:     make(chan struct{}),
	}, nil
}

// Start starts the IPC server
func (s *Server) Start() error {
	listener, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen on socket: %w", err)
	}

	s.listener = listener
	log.Printf("IPC server listening on %s", s.socketPath)

	go s.acceptLoop()

	return nil
}

// Stop stops the IPC server
func (s *Server) Stop() {
	close(s.stopCh)

	if s.listener != nil {
		s.listener.Close()
	}

	// Close all client connections
	s.mu.Lock()
	for conn := range s.clients {
		conn.Close()
	}
	s.mu.Unlock()

	// Remove socket file
	os.Remove(s.socketPath)

	log.Println("IPC server stopped")
}

func (s *Server) acceptLoop() {
	for {
		select {
		case <-s.stopCh:
			return
		default:
		}

		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.stopCh:
				return
			default:
				log.Printf("Accept error: %v", err)
				continue
			}
		}

		client := &ConnectedClient{
			conn:          conn,
			subscriptions: make(map[string]bool),
		}

		s.mu.Lock()
		s.clients[conn] = client
		s.mu.Unlock()

		go s.handleConnectedClient(client)
	}
}

func (s *Server) handleConnectedClient(client *ConnectedClient) {
	defer func() {
		client.conn.Close()
		s.mu.Lock()
		delete(s.clients, client.conn)
		s.mu.Unlock()
		log.Println("ConnectedClient disconnected")
	}()

	log.Println("ConnectedClient connected")

	scanner := bufio.NewScanner(client.conn)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		s.handleMessage(client, []byte(line))
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Scanner error: %v", err)
	}
}

func (s *Server) handleMessage(client *ConnectedClient, data []byte) {
	var req protocol.Request
	if err := json.Unmarshal(data, &req); err != nil {
		s.sendError(client, nil, protocol.ParseError, "Failed to parse request")
		return
	}

	// Validate JSON-RPC version
	if req.JSONRPC != "2.0" {
		s.sendError(client, req.ID, protocol.InvalidRequest, "Invalid JSON-RPC version")
		return
	}

	// Route to method handler
	switch req.Method {
	case "getState":
		s.handleGetState(client, req)
	case "getDiff":
		s.handleGetDiff(client, req)
	case "getAnalysis":
		s.handleGetAnalysis(client, req)
	case "triggerAnalysis":
		s.handleTriggerAnalysis(client, req)
	case "subscribe":
		s.handleSubscribe(client, req)
	case "ping":
		s.handlePing(client, req)
	default:
		s.sendError(client, req.ID, protocol.MethodNotFound, fmt.Sprintf("Method not found: %s", req.Method))
	}
}

func (s *Server) handleGetState(client *ConnectedClient, req protocol.Request) {
	sys := s.state.GetSystem()
	idx := s.state.GetIndex()
	diff := s.state.GetDiff()

	// Limit uncovered files to prevent huge responses (UI doesn't need all of them)
	limitedIdx := *idx
	if len(limitedIdx.Uncovered) > 50 {
		limitedIdx.Uncovered = limitedIdx.Uncovered[:50]
	}

	result := protocol.GetStateResult{
		System: sys,
		Index:  &limitedIdx,
		Diff:   diff,
	}

	s.sendResponse(client, req.ID, result)
}

func (s *Server) handleGetDiff(client *ConnectedClient, req protocol.Request) {
	// For now, return an empty response
	// TODO: Implement diff calculation in daemon
	s.sendResponse(client, req.ID, map[string]interface{}{
		"base":    "main",
		"head":    "HEAD",
		"changes": []interface{}{},
	})
}

func (s *Server) handleSubscribe(client *ConnectedClient, req protocol.Request) {
	var params protocol.SubscribeParams
	paramsBytes, _ := json.Marshal(req.Params)
	if err := json.Unmarshal(paramsBytes, &params); err != nil {
		s.sendError(client, req.ID, protocol.InvalidParams, "Invalid subscribe params")
		return
	}

	// Register subscriptions
	for _, event := range params.Events {
		client.subscriptions[event] = true
	}

	s.sendResponse(client, req.ID, map[string]interface{}{
		"subscribed": params.Events,
	})

	log.Printf("ConnectedClient subscribed to: %v", params.Events)
}

func (s *Server) handlePing(client *ConnectedClient, req protocol.Request) {
	s.sendResponse(client, req.ID, map[string]string{
		"status": "ok",
	})
}

func (s *Server) sendResponse(client *ConnectedClient, id interface{}, result interface{}) {
	resp := protocol.Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		return
	}

	data = append(data, '\n')
	client.conn.Write(data)
}

func (s *Server) sendError(client *ConnectedClient, id interface{}, code int, message string) {
	resp := protocol.Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: &protocol.Error{
			Code:    code,
			Message: message,
		},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Failed to marshal error: %v", err)
		return
	}

	data = append(data, '\n')
	client.conn.Write(data)
}

func (s *Server) handleGetAnalysis(client *ConnectedClient, req protocol.Request) {
	analysis := s.state.GetAnalysis()
	isLoading := s.state.IsAnalysisLoading()
	isStale := s.state.IsAnalysisStale()

	result := map[string]interface{}{
		"analysis":  analysis,
		"loading":   isLoading,
		"stale":     isStale,
	}

	s.sendResponse(client, req.ID, result)
}

func (s *Server) handleTriggerAnalysis(client *ConnectedClient, req protocol.Request) {
	if s.analysisTrigger != nil {
		// Trigger analysis in background
		go s.analysisTrigger(true)
		s.sendResponse(client, req.ID, map[string]interface{}{
			"triggered": true,
		})
	} else {
		s.sendResponse(client, req.ID, map[string]interface{}{
			"triggered": false,
			"error":     "analysis trigger not configured",
		})
	}
}

// SetAnalysisTrigger sets the function to call when analysis is requested
func (s *Server) SetAnalysisTrigger(fn AnalysisTriggerFunc) {
	s.analysisTrigger = fn
}

// BroadcastAnalysisUpdated sends an analysis updated notification to subscribed clients
func (s *Server) BroadcastAnalysisUpdated() {
	notification := protocol.Notification{
		JSONRPC: "2.0",
		Method:  "analysisUpdated",
		Params:  map[string]interface{}{},
	}

	data, err := json.Marshal(notification)
	if err != nil {
		log.Printf("Failed to marshal notification: %v", err)
		return
	}

	data = append(data, '\n')

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		if client.subscriptions["analysisUpdated"] {
			client.conn.Write(data)
		}
	}
}

// BroadcastFileChanged sends a file changed notification to subscribed clients
func (s *Server) BroadcastFileChanged(path string) {
	notification := protocol.Notification{
		JSONRPC: "2.0",
		Method:  "fileChanged",
		Params: protocol.FileChangedParams{
			File: path,
		},
	}

	data, err := json.Marshal(notification)
	if err != nil {
		log.Printf("Failed to marshal notification: %v", err)
		return
	}

	data = append(data, '\n')

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		if client.subscriptions["fileChanged"] {
			client.conn.Write(data)
		}
	}
}
