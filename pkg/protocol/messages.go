package protocol

// JSON-RPC 2.0 protocol definitions

// Request represents a JSON-RPC request
type Request struct {
	JSONRPC string      `json:"jsonrpc"` // Always "2.0"
	ID      interface{} `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// Response represents a JSON-RPC response
type Response struct {
	JSONRPC string      `json:"jsonrpc"` // Always "2.0"
	ID      interface{} `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *Error      `json:"error,omitempty"`
}

// Notification represents a JSON-RPC notification (no response expected)
type Notification struct {
	JSONRPC string      `json:"jsonrpc"` // Always "2.0"
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// Error represents a JSON-RPC error
type Error struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Standard error codes
const (
	ParseError     = -32700
	InvalidRequest = -32600
	MethodNotFound = -32601
	InvalidParams  = -32602
	InternalError  = -32603
)

// GetStateParams represents parameters for getState method
type GetStateParams struct {
	View string `json:"view"` // "domain", "layer", etc.
}

// GetStateResult represents the result of getState
type GetStateResult struct {
	System interface{} `json:"system"` // System definition
	Index  interface{} `json:"index"`  // Index data
	Diff   interface{} `json:"diff"`   // Diff data
}

// FileChangedParams represents a file change notification
type FileChangedParams struct {
	File      string `json:"file"`
	Domain    string `json:"domain,omitempty"`
	Component string `json:"component,omitempty"`
	Layer     string `json:"layer,omitempty"`
}

// SubscribeParams represents subscription parameters
type SubscribeParams struct {
	Events []string `json:"events"` // ["fileChanged", "indexUpdated", etc.]
}
