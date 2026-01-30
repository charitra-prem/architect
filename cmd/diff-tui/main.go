package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"
)

// Styles
var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	domainStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	compStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	fileStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	addStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	delStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	footerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
)

// System represents system.yaml
type System struct {
	Domains map[string]Domain `yaml:"domains"`
	Layers  []string          `yaml:"layers"`
}

type Domain struct {
	Description string               `yaml:"description"`
	Components  map[string]Component `yaml:"components"`
}

type Component struct {
	Description string   `yaml:"description"`
	Files       []string `yaml:"files"`
	Layer       string   `yaml:"layer"`
}

// Change represents a file change
type Change struct {
	Path      string
	Status    string // A, M, D
	Additions int
	Deletions int
	Domain    string
	Component string
}

// Model is the TUI state
type Model struct {
	system    *System
	changes   []Change
	byDomain  map[string]map[string][]Change // domain -> component -> changes
	expanded  map[string]bool
	cursor    int
	lines     []string
	lineTypes []string // "domain", "component", "file"
	lineKeys  []string // domain name or domain/component
	width     int
	height    int
	rootPath  string
}

func main() {
	cwd, _ := os.Getwd()
	
	// Load system
	system, err := loadSystem(cwd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading system.yaml: %v\n", err)
		fmt.Fprintf(os.Stderr, "Run 'architect init' first\n")
		os.Exit(1)
	}

	// Get changes
	changes := getChanges(cwd, system)

	// Group by domain
	byDomain := groupByDomain(changes)

	m := Model{
		system:   system,
		changes:  changes,
		byDomain: byDomain,
		expanded: make(map[string]bool),
		rootPath: cwd,
	}
	
	// Initial build
	m = m.rebuild()

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m = m.rebuild()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "j", "down":
			if m.cursor < len(m.lines)-1 {
				m.cursor++
			}
			return m, nil
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "enter", " ":
			if m.cursor < len(m.lineTypes) {
				key := m.lineKeys[m.cursor]
				if m.lineTypes[m.cursor] == "domain" || m.lineTypes[m.cursor] == "component" {
					m.expanded[key] = !m.expanded[key]
					m = m.rebuild()
				}
			}
			return m, nil
		case "r":
			// Refresh
			m.changes = getChanges(m.rootPath, m.system)
			m.byDomain = groupByDomain(m.changes)
			m = m.rebuild()
			return m, nil
		}
	}
	return m, nil
}

func (m Model) View() string {
	var b strings.Builder

	// Title
	total := len(m.changes)
	b.WriteString(titleStyle.Render(fmt.Sprintf("📊 System Diff (%d files changed)", total)))
	b.WriteString("\n\n")

	if total == 0 {
		b.WriteString(fileStyle.Render("No uncommitted changes."))
		b.WriteString("\n\n")
		b.WriteString(footerStyle.Render("r refresh • q quit"))
		return b.String()
	}

	// Render lines
	for i, line := range m.lines {
		if i == m.cursor {
			b.WriteString(selectedStyle.Render(line))
		} else {
			b.WriteString(line)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(footerStyle.Render("j/k navigate • enter expand • r refresh • q quit"))

	return b.String()
}

func (m Model) rebuild() Model {
	m.lines = nil
	m.lineTypes = nil
	m.lineKeys = nil

	// Sort domains
	var domains []string
	for d := range m.byDomain {
		domains = append(domains, d)
	}
	sort.Strings(domains)

	for _, domain := range domains {
		components := m.byDomain[domain]
		
		// Count totals for domain
		var domainAdd, domainDel, domainFiles int
		for _, files := range components {
			domainFiles += len(files)
			for _, f := range files {
				domainAdd += f.Additions
				domainDel += f.Deletions
			}
		}

		// Domain line
		icon := "▶"
		if m.expanded[domain] {
			icon = "▼"
		}
		domainLine := fmt.Sprintf("%s %s", icon, domainStyle.Render(domain))
		domainLine += fileStyle.Render(fmt.Sprintf(" (%d files", domainFiles))
		if domainAdd > 0 || domainDel > 0 {
			domainLine += " " + addStyle.Render(fmt.Sprintf("+%d", domainAdd))
			domainLine += " " + delStyle.Render(fmt.Sprintf("-%d", domainDel))
		}
		domainLine += fileStyle.Render(")")

		m.lines = append(m.lines, domainLine)
		m.lineTypes = append(m.lineTypes, "domain")
		m.lineKeys = append(m.lineKeys, domain)

		if !m.expanded[domain] {
			continue
		}

		// Sort components
		var compNames []string
		for c := range components {
			compNames = append(compNames, c)
		}
		sort.Strings(compNames)

		for _, comp := range compNames {
			files := components[comp]
			
			var compAdd, compDel int
			for _, f := range files {
				compAdd += f.Additions
				compDel += f.Deletions
			}

			compKey := domain + "/" + comp
			icon := "  ▶"
			if m.expanded[compKey] {
				icon = "  ▼"
			}

			compLine := fmt.Sprintf("%s %s", icon, compStyle.Render(comp))
			compLine += fileStyle.Render(fmt.Sprintf(" (%d files", len(files)))
			if compAdd > 0 || compDel > 0 {
				compLine += " " + addStyle.Render(fmt.Sprintf("+%d", compAdd))
				compLine += " " + delStyle.Render(fmt.Sprintf("-%d", compDel))
			}
			compLine += fileStyle.Render(")")

			m.lines = append(m.lines, compLine)
			m.lineTypes = append(m.lineTypes, "component")
			m.lineKeys = append(m.lineKeys, compKey)

			if !m.expanded[compKey] {
				continue
			}

			// Files
			for _, f := range files {
				status := "~"
				if f.Status == "A" {
					status = "+"
				} else if f.Status == "D" {
					status = "-"
				}

				fileLine := fmt.Sprintf("    %s %s", status, fileStyle.Render(f.Path))
				if f.Additions > 0 || f.Deletions > 0 {
					fileLine += " " + addStyle.Render(fmt.Sprintf("+%d", f.Additions))
					fileLine += " " + delStyle.Render(fmt.Sprintf("-%d", f.Deletions))
				}

				m.lines = append(m.lines, fileLine)
				m.lineTypes = append(m.lineTypes, "file")
				m.lineKeys = append(m.lineKeys, f.Path)
			}
		}
	}

	return m
}

func loadSystem(rootPath string) (*System, error) {
	path := filepath.Join(rootPath, ".architect", "system.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var sys System
	if err := yaml.Unmarshal(data, &sys); err != nil {
		return nil, err
	}

	return &sys, nil
}

func getChanges(rootPath string, system *System) []Change {
	var changes []Change

	// Get git diff --name-status HEAD
	cmd := exec.Command("git", "diff", "--name-status", "HEAD")
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		return changes
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		path := parts[1]
		if strings.HasPrefix(path, ".architect/") {
			continue
		}

		change := Change{
			Path:   path,
			Status: parts[0],
		}

		// Get stats
		statsCmd := exec.Command("git", "diff", "--numstat", "HEAD", "--", path)
		statsCmd.Dir = rootPath
		statsOut, _ := statsCmd.Output()
		if len(statsOut) > 0 {
			statsParts := strings.Fields(string(statsOut))
			if len(statsParts) >= 2 {
				fmt.Sscanf(statsParts[0], "%d", &change.Additions)
				fmt.Sscanf(statsParts[1], "%d", &change.Deletions)
			}
		}

		// Map to domain/component
		change.Domain, change.Component = mapToComponent(path, system)

		changes = append(changes, change)
	}

	// Also get untracked files
	cmd = exec.Command("git", "ls-files", "--others", "--exclude-standard")
	cmd.Dir = rootPath
	output, _ = cmd.Output()
	scanner = bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		path := scanner.Text()
		if path == "" || strings.HasPrefix(path, ".architect/") {
			continue
		}

		change := Change{
			Path:   path,
			Status: "A",
		}
		change.Domain, change.Component = mapToComponent(path, system)
		changes = append(changes, change)
	}

	return changes
}

func mapToComponent(path string, system *System) (string, string) {
	for domainName, domain := range system.Domains {
		for compName, comp := range domain.Components {
			for _, pattern := range comp.Files {
				if matchGlob(path, pattern) {
					return domainName, compName
				}
			}
		}
	}
	return "uncategorized", "uncategorized"
}

func matchGlob(path, pattern string) bool {
	// Simple glob matching
	pattern = strings.TrimSuffix(pattern, "/**")
	pattern = strings.TrimSuffix(pattern, "/*")
	return strings.HasPrefix(path, pattern)
}

func groupByDomain(changes []Change) map[string]map[string][]Change {
	result := make(map[string]map[string][]Change)
	for _, c := range changes {
		if result[c.Domain] == nil {
			result[c.Domain] = make(map[string][]Change)
		}
		result[c.Domain][c.Component] = append(result[c.Domain][c.Component], c)
	}
	return result
}
