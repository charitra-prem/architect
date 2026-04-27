package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/chati/architect/internal/search"
)

func TestViewFitsTerminalDimensions(t *testing.T) {
	sizes := []struct{ w, h int }{
		{80, 24},
		{120, 40},
		{60, 20},
		{200, 50},
		{40, 15},
	}

	for _, sz := range sizes {
		m := SearchModel{width: sz.w, height: sz.h}
		view := m.View()
		lines := strings.Split(view, "\n")

		if len(lines) > sz.h+2 { // lipgloss may add trailing newline
			t.Errorf("%dx%d: view has %d lines, expected <= %d",
				sz.w, sz.h, len(lines), sz.h)
		}

		for i, line := range lines {
			// Visual width (ignore ANSI)
			vw := visualWidth(line)
			if vw > sz.w+2 { // small margin for rounding
				t.Errorf("%dx%d line %d: visual width %d > %d: %q",
					sz.w, sz.h, i, vw, sz.w, line)
			}
		}
	}
}

func TestWindowSizeSetsFields(t *testing.T) {
	m := SearchModel{}
	msg := tea.WindowSizeMsg{Width: 100, Height: 30}
	up, _ := m.Update(msg)
	m2 := up.(SearchModel)

	if m2.width != 100 || m2.height != 30 {
		t.Errorf("expected 100x30, got %dx%d", m2.width, m2.height)
	}
	if m2.searchInput.Width != 90 {
		t.Errorf("expected searchInput width 90, got %d", m2.searchInput.Width)
	}
}

func TestScrollBounds(t *testing.T) {
	m := SearchModel{width: 80, height: 24, scrollOffset: 0}

	// PgDown
	up, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m2 := up.(SearchModel)
	if m2.scrollOffset < 0 {
		t.Error("scrollOffset should not be negative")
	}

	// PgUp past zero
	m2.scrollOffset = 5
	up, _ = m2.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m3 := up.(SearchModel)
	if m3.scrollOffset < 0 {
		t.Error("scrollOffset should not go below 0")
	}
}

func TestResultsHeightCalculation(t *testing.T) {
	m := SearchModel{width: 80, height: 24}
	h := m.resultsHeight()
	if h <= 0 || h > 24 {
		t.Errorf("resultsHeight should be sensible, got %d", h)
	}

	m2 := SearchModel{width: 80, height: 10}
	h2 := m2.resultsHeight()
	if h2 >= 10 {
		t.Errorf("resultsHeight should be < total height, got %d for height 10", h2)
	}
}

func TestCacheResultLinesTruncates(t *testing.T) {
	m := SearchModel{width: 40, height: 24}
	m.response = &search.Response{
		Answer: strings.Repeat("A", 100) + "\nshort line",
	}
	m.cacheResultLines()

	if len(m.resultLines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(m.resultLines))
	}

	runes := []rune(m.resultLines[0])
	maxW := 40 - 2
	if len(runes) > maxW {
		t.Errorf("line 0 rune len %d > maxW %d", len(runes), maxW)
	}
}

// visualWidth strips ANSI codes and returns rune count
func visualWidth(s string) int {
	var count int
	inEsc := false
	for _, r := range s {
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if inEsc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		count++
	}
	return count
}
