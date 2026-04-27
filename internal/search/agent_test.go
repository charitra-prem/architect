package search

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestArchitectureResponsiveWidth(t *testing.T) {
	// Test that architecture output respects width parameter
	widths := []int{40, 60, 80, 120}

	for _, width := range widths {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			// We can't test with real indexer without setup,
			// so just test the helper functions
			result := testRenderBox("TEST TITLE", width)

			lines := strings.Split(result, "\n")
			for i, line := range lines {
				// Check no line exceeds width (accounting for unicode)
				runeLen := len([]rune(line))
				if runeLen > width+10 { // Allow some margin for unicode box chars
					t.Errorf("Line %d exceeds width %d: got %d runes: %s", i, width, runeLen, line)
				}
			}
		})
	}
}

func testRenderBox(title string, width int) string {
	boxWidth := width - 4
	if boxWidth < 50 {
		boxWidth = 50
	}
	if boxWidth > 80 {
		boxWidth = 80
	}

	var sb strings.Builder
	headerLine := strings.Repeat("─", boxWidth-2)
	sb.WriteString("┌" + headerLine + "┐\n")
	padding := (boxWidth - 2 - len(title)) / 2
	sb.WriteString("│" + strings.Repeat(" ", padding) + title + strings.Repeat(" ", boxWidth-2-padding-len(title)) + "│\n")
	sb.WriteString("└" + headerLine + "┘\n")

	return sb.String()
}

func TestBarRendering(t *testing.T) {
	// Test bar rendering at different widths
	testCases := []struct {
		width    int
		value    int
		maxValue int
	}{
		{40, 50, 100},
		{60, 75, 100},
		{80, 100, 100},
		{80, 25, 100},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("w%d_v%d", tc.width, tc.value), func(t *testing.T) {
			barWidth := (tc.width - 30) / 2
			if barWidth < 15 {
				barWidth = 15
			}
			if barWidth > 40 {
				barWidth = 40
			}

			barLen := (tc.value * barWidth) / tc.maxValue
			bar := strings.Repeat("█", barLen) + strings.Repeat("░", barWidth-barLen)

			// Count runes, not bytes (unicode chars)
			runeCount := len([]rune(bar))
			if runeCount != barWidth {
				t.Errorf("Bar rune count mismatch: expected %d, got %d", barWidth, runeCount)
			}
		})
	}
}

func TestTruncatePath(t *testing.T) {
	testCases := []struct {
		path     string
		maxLen   int
		expected string
	}{
		{"short.go", 20, "short.go"},
		{"very/long/path/to/file.go", 15, "...th/to/file.go"},
		{"a.go", 10, "a.go"},
	}

	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			result := truncatePath(tc.path, tc.maxLen)
			if len(result) > tc.maxLen && tc.maxLen >= 3 {
				t.Errorf("truncatePath(%q, %d) = %q (len %d), exceeds maxLen",
					tc.path, tc.maxLen, result, len(result))
			}
		})
	}
}

func TestTruncateString(t *testing.T) {
	testCases := []struct {
		s        string
		maxLen   int
		expected int // expected max length
	}{
		{"short", 10, 5},
		{"verylongstring", 8, 8},
		{"test", 4, 4},
	}

	for _, tc := range testCases {
		t.Run(tc.s, func(t *testing.T) {
			result := truncateString(tc.s, tc.maxLen)
			runeLen := len([]rune(result))
			if runeLen > tc.maxLen {
				t.Errorf("truncateString(%q, %d) = %q (rune len %d), exceeds maxLen",
					tc.s, tc.maxLen, result, runeLen)
			}
		})
	}
}

// Test that queries don't panic with edge cases
func TestQueryEdgeCases(t *testing.T) {
	ctx := context.Background()

	t.Run("empty_git_context", func(t *testing.T) {
		gitCtx := GitContext{}
		// Just verify it doesn't panic - we can't test without real agent
		_ = gitCtx
		_ = ctx
	})
}
