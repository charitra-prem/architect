package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/chati/architect/internal/graph"
	"github.com/chati/architect/internal/parser/typescript"
	"github.com/chati/architect/internal/storage/memory"
	"github.com/chati/architect/pkg/types"
)

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	itemStyle = lipgloss.NewStyle().
		PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
		PaddingLeft(2).
		Foreground(lipgloss.Color("#7D56F4"))

	infoStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888")).
		PaddingLeft(2)
)

// item represents a list item
type item struct {
	title       string
	description string
	node        *types.Node
}

func (i item) FilterValue() string { return i.title }
func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description }

// model represents the TUI state
type model struct {
	store       *memory.Store
	list        list.Model
	selected    *types.Node
	view        string // "list", "detail"
	layers      []string
	currentLayer string
}

func initialModel(rootDir string) model {
	// Build the graph
	store, nodes := buildGraph(rootDir)
	
	// Create list items
	var items []list.Item
	for _, node := range nodes {
		exported := ""
		if node.Architecture.IsPublic {
			exported = " [exported]"
		}
		items = append(items, item{
			title:       node.Name,
			description: fmt.Sprintf("%s in %s%s", node.Type, node.Architecture.Layer, exported),
			node:        node,
		})
	}

	l := list.New(items, list.NewDefaultDelegate(), 80, 20)
	l.Title = "🏗️  Architecture View"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)

	return model{
		store:  store,
		list:   l,
		view:   "list",
		layers: []string{"ui", "api", "service", "data", "platform"},
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
			
		case "enter":
			if i, ok := m.list.SelectedItem().(item); ok {
				m.selected = i.node
				m.view = "detail"
			}
			
		case "esc", "b":
			if m.view == "detail" {
				m.view = "list"
				m.selected = nil
			}
			
		case "1", "2", "3", "4", "5":
			// Filter by layer
			idx := int(msg.Runes[0] - '1')
			if idx < len(m.layers) {
				m.filterByLayer(m.layers[idx])
			}
			
		case "a":
			// Show all
			m.showAll()
		}

	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		return m, nil
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.view == "detail" && m.selected != nil {
		return m.detailView()
	}
	return m.listView()
}

func (m model) listView() string {
	var b strings.Builder
	
	b.WriteString(titleStyle.Render("Architect - System Cognition Layer"))
	b.WriteString("\n\n")
	
	// Show layer filters
	b.WriteString("Filters: ")
	for i, layer := range m.layers {
		key := fmt.Sprintf("%d", i+1)
		if m.currentLayer == layer {
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render("["+key+":"+layer+"]"))
		} else {
			b.WriteString(fmt.Sprintf("[%s:%s]", key, layer))
		}
		b.WriteString(" ")
	}
	b.WriteString("[a:all] [q:quit]\n\n")
	
	b.WriteString(m.list.View())
	
	return b.String()
}

func (m model) detailView() string {
	node := m.selected
	
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("📄 %s", node.Name)))
	b.WriteString("\n\n")
	
	b.WriteString(itemStyle.Render(fmt.Sprintf("Type:     %s", node.Type)))
	b.WriteString("\n")
	b.WriteString(itemStyle.Render(fmt.Sprintf("Layer:    %s", node.Architecture.Layer)))
	b.WriteString("\n")
	b.WriteString(itemStyle.Render(fmt.Sprintf("File:     %s:%d", node.Location.FilePath, node.Location.StartLine)))
	b.WriteString("\n")
	b.WriteString(itemStyle.Render(fmt.Sprintf("Exported: %v", node.Architecture.IsPublic)))
	b.WriteString("\n")
	
	if node.Architecture.Domain != "" {
		b.WriteString(itemStyle.Render(fmt.Sprintf("Domain:   %s", node.Architecture.Domain)))
		b.WriteString("\n")
	}
	
	b.WriteString("\n")
	b.WriteString(infoStyle.Render("Confidence: "))
	b.WriteString(confidenceBar(node.Confidence.Score))
	b.WriteString(fmt.Sprintf(" %.0f%%", node.Confidence.Score*100))
	b.WriteString("\n")
	
	b.WriteString("\n")
	b.WriteString(infoStyle.Render("Press [b] to go back"))
	
	return b.String()
}

func (m *model) filterByLayer(layer string) {
	m.currentLayer = layer
	nodes, _ := m.store.GetNodesByLayer(layer)
	
	var items []list.Item
	for _, node := range nodes {
		exported := ""
		if node.Architecture.IsPublic {
			exported = " [exported]"
		}
		items = append(items, item{
			title:       node.Name,
			description: fmt.Sprintf("%s in %s%s", node.Type, node.Architecture.Layer, exported),
			node:        node,
		})
	}
	
	m.list.SetItems(items)
	m.list.Title = fmt.Sprintf("🏗️  %s Layer", strings.ToUpper(layer))
}

func (m *model) showAll() {
	m.currentLayer = ""
	var items []list.Item
	
	// Get all layers and their nodes
	for _, layer := range m.layers {
		nodes, _ := m.store.GetNodesByLayer(layer)
		for _, node := range nodes {
			exported := ""
			if node.Architecture.IsPublic {
				exported = " [exported]"
			}
			items = append(items, item{
				title:       node.Name,
				description: fmt.Sprintf("%s in %s%s", node.Type, node.Architecture.Layer, exported),
				node:        node,
			})
		}
	}
	
	m.list.SetItems(items)
	m.list.Title = "🏗️  Architecture View"
}

func confidenceBar(score float64) string {
	width := 20
	filled := int(score * float64(width))
	empty := width - filled
	
	bar := lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render(strings.Repeat("█", filled))
	bar += lipgloss.NewStyle().Foreground(lipgloss.Color("#333333")).Render(strings.Repeat("░", empty))
	
	return "[" + bar + "]"
}

func buildGraph(rootDir string) (*memory.Store, []*types.Node) {
	store := memory.NewStore()
	registry := types.NewParserRegistry()
	registry.Register(typescript.NewParser())
	builder := graph.NewBuilder(store, registry)

	var files []types.File
	filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && (info.Name() == "node_modules" || info.Name() == ".git") {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" {
			content, _ := os.ReadFile(path)
			relPath, _ := filepath.Rel(rootDir, path)
			files = append(files, types.File{
				Path:    relPath,
				Content: content,
			})
		}
		return nil
	})

	ctx := context.Background()
	builder.BuildFromFiles(ctx, files)

	// Collect all nodes
	var allNodes []*types.Node
	for _, layer := range []string{"ui", "api", "service", "data", "platform"} {
		nodes, _ := store.GetNodesByLayer(layer)
		allNodes = append(allNodes, nodes...)
	}

	return store, allNodes
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <project-directory>\n", os.Args[0])
		os.Exit(1)
	}

	rootDir := os.Args[1]
	
	p := tea.NewProgram(initialModel(rootDir), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
