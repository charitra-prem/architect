package claude

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Client interfaces with Claude for analysis
type Client struct {
	rootPath  string
	timeout   time.Duration
	claudePath string
}

// NewClient creates a new Claude client
func NewClient(rootPath string) *Client {
	// Check for CLAUDE_PATH env var, otherwise try to find it
	claudePath := os.Getenv("CLAUDE_PATH")
	if claudePath == "" {
		// Try common locations
		paths := []string{
			"/opt/homebrew/bin/claude",
			"/usr/local/bin/claude",
			"claude", // Rely on PATH
		}
		for _, p := range paths {
			if _, err := exec.LookPath(p); err == nil {
				claudePath = p
				break
			}
		}
		if claudePath == "" {
			claudePath = "claude" // Fallback
		}
	}

	return &Client{
		rootPath:   rootPath,
		timeout:    5 * time.Minute, // Analysis can take a while
		claudePath: claudePath,
	}
}

// SetTimeout sets the timeout for Claude calls
func (c *Client) SetTimeout(d time.Duration) {
	c.timeout = d
}

// Analyze sends a prompt to Claude and returns the response
func (c *Client) Analyze(prompt string) (string, error) {
	return c.AnalyzeWithContext(context.Background(), prompt)
}

// AnalyzeWithContext sends a prompt to Claude with context for cancellation
func (c *Client) AnalyzeWithContext(ctx context.Context, prompt string) (string, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	// Use claude CLI with --print flag for non-interactive output
	// Prompt is passed as the final argument
	cmd := exec.CommandContext(ctx, c.claudePath, "--print", "--dangerously-skip-permissions", prompt)
	cmd.Dir = c.rootPath

	// Inherit environment variables including ANTHROPIC_API_KEY
	cmd.Env = os.Environ()

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	output := strings.TrimSpace(stdout.String())
	errOutput := strings.TrimSpace(stderr.String())

	// Check for API key errors (claude outputs these to stdout)
	if strings.Contains(output, "Invalid API key") || strings.Contains(output, "API key") {
		return "", fmt.Errorf("claude CLI not authenticated. Run 'claude' interactively to login, or set ANTHROPIC_API_KEY")
	}

	if err != nil {
		// Check if it was a timeout
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("claude analysis timed out after %v", c.timeout)
		}

		// Check if claude is not installed
		if strings.Contains(err.Error(), "executable file not found") {
			return "", fmt.Errorf("claude CLI not found. Install with: npm install -g @anthropic-ai/claude-code")
		}

		return "", fmt.Errorf("claude analysis failed: %w\nstderr: %s\nstdout: %s", err, errOutput, output)
	}

	if output == "" {
		return "", fmt.Errorf("claude returned empty response")
	}

	return output, nil
}

// IsAvailable checks if the Claude CLI is available
func (c *Client) IsAvailable() bool {
	cmd := exec.Command(c.claudePath, "--version")
	err := cmd.Run()
	return err == nil
}

// GetVersion returns the Claude CLI version
func (c *Client) GetVersion() (string, error) {
	cmd := exec.Command(c.claudePath, "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}
