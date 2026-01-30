package tui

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
	simpleTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	simpleDomainStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	simpleCompStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	simpleFileStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	simpleAddStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	simpleDelStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	simpleSelectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	simpleFooterStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
)

// SimpleSystem represents system.yaml
type SimpleSystem struct {
	Domains map[string]SimpleDomain `yaml:"domains"`
}

type SimpleDomain struct {
	Description string                   `yaml:"description"`
	Components  map[string]SimpleComponent `yaml:"components"`
}

type SimpleComponent struct {
	Files []string `yaml:"files"`
	Layer string   `yaml:"layer"`
}

// SimpleChange represents a file change
type SimpleChange struct {
	Path      string
	Status    string
	Additions int
	Deletions int
	Domain    string
	Component string
}

// SimpleModel is the TUI state
type SimpleModel struct {
	system    *SimpleSystem
	changes   []SimpleChange
	byDomain  map[string]map[string][]SimpleChange
	expanded  map[string]bool
	cursor    int
	lines     []string
	lineTypes []string
	lineKeys  []string
	rootPath  string
}

// NewSimpleModel creates a new simple TUI model
func NewSimpleModel(rootPath string) SimpleModel {
	system, _ := loadSimpleSystem(rootPath)
	changes := getSimpleChanges(rootPath, system)
	byDomain := groupSimpleByDomain(changes)

	m := SimpleModel{
		system:   system,
		changes:  changes,
		byDomain: byDomain,
		expanded: make(map[string]bool),
		rootPath: rootPath,
	}
	return m.rebuild()
}

func (m SimpleModel) Init() tea.Cmd {
	return nil
}

func (m SimpleModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "j", "down":
			if m.cursor < len(m.lines)-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "enter", " ":
			if m.cursor < len(m.lineKeys) {
				key := m.lineKeys[m.cursor]
				if m.lineTypes[m.cursor] == "domain" || m.lineTypes[m.cursor] == "component" {
					m.expanded[key] = !m.expanded[key]
					m = m.rebuild()
				}
			}
		case "r":
			m.changes = getSimpleChanges(m.rootPath, m.system)
			m.byDomain = groupSimpleByDomain(m.changes)
			m = m.rebuild()
		}
	}
	return m, nil
}

func (m SimpleModel) View() string {
	var b strings.Builder

	total := len(m.changes)
	b.WriteString(simpleTitleStyle.Render(fmt.Sprintf("📊 System Diff (%d files changed)", total)))
	b.WriteString("\n\n")

	if total == 0 {
		b.WriteString(simpleFileStyle.Render("No uncommitted changes."))
		b.WriteString("\n\n")
		b.WriteString(simpleFooterStyle.Render("r refresh • q quit"))
		return b.String()
	}

	for i, line := range m.lines {
		if i == m.cursor {
			b.WriteString(simpleSelectedStyle.Render(line))
		} else {
			b.WriteString(line)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(simpleFooterStyle.Render("j/k navigate • enter expand • r refresh • q quit"))
	return b.String()
}

func (m SimpleModel) rebuild() SimpleModel {
	m.lines = nil
	m.lineTypes = nil
	m.lineKeys = nil

	var domains []string
	for d := range m.byDomain {
		domains = append(domains, d)
	}
	sort.Strings(domains)

	for _, domain := range domains {
		components := m.byDomain[domain]

		var domainAdd, domainDel, domainFiles int
		for _, files := range components {
			domainFiles += len(files)
			for _, f := range files {
				domainAdd += f.Additions
				domainDel += f.Deletions
			}
		}

		icon := "▶"
		if m.expanded[domain] {
			icon = "▼"
		}
		line := fmt.Sprintf("%s %s", icon, simpleDomainStyle.Render(domain))
		line += simpleFileStyle.Render(fmt.Sprintf(" (%d files", domainFiles))
		if domainAdd > 0 || domainDel > 0 {
			line += " " + simpleAddStyle.Render(fmt.Sprintf("+%d", domainAdd))
			line += " " + simpleDelStyle.Render(fmt.Sprintf("-%d", domainDel))
		}
		line += simpleFileStyle.Render(")")

		m.lines = append(m.lines, line)
		m.lineTypes = append(m.lineTypes, "domain")
		m.lineKeys = append(m.lineKeys, domain)

		if !m.expanded[domain] {
			continue
		}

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

			line := fmt.Sprintf("%s %s", icon, simpleCompStyle.Render(comp))
			line += simpleFileStyle.Render(fmt.Sprintf(" (%d files", len(files)))
			if compAdd > 0 || compDel > 0 {
				line += " " + simpleAddStyle.Render(fmt.Sprintf("+%d", compAdd))
				line += " " + simpleDelStyle.Render(fmt.Sprintf("-%d", compDel))
			}
			line += simpleFileStyle.Render(")")

			m.lines = append(m.lines, line)
			m.lineTypes = append(m.lineTypes, "component")
			m.lineKeys = append(m.lineKeys, compKey)

			if !m.expanded[compKey] {
				continue
			}

			for _, f := range files {
				status := "~"
				if f.Status == "A" {
					status = "+"
				} else if f.Status == "D" {
					status = "-"
				}

				line := fmt.Sprintf("    %s %s", status, simpleFileStyle.Render(f.Path))
				if f.Additions > 0 || f.Deletions > 0 {
					line += " " + simpleAddStyle.Render(fmt.Sprintf("+%d", f.Additions))
					line += " " + simpleDelStyle.Render(fmt.Sprintf("-%d", f.Deletions))
				}

				m.lines = append(m.lines, line)
				m.lineTypes = append(m.lineTypes, "file")
				m.lineKeys = append(m.lineKeys, f.Path)
			}
		}
	}

	return m
}

func loadSimpleSystem(rootPath string) (*SimpleSystem, error) {
	path := filepath.Join(rootPath, ".architect", "system.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return &SimpleSystem{Domains: make(map[string]SimpleDomain)}, err
	}

	var sys SimpleSystem
	yaml.Unmarshal(data, &sys)
	return &sys, nil
}

func getSimpleChanges(rootPath string, system *SimpleSystem) []SimpleChange {
	var changes []SimpleChange

	cmd := exec.Command("git", "diff", "--name-status", "HEAD")
	cmd.Dir = rootPath
	output, _ := cmd.Output()

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 2 || strings.HasPrefix(parts[1], ".architect/") {
			continue
		}

		change := SimpleChange{Path: parts[1], Status: parts[0]}

		statsCmd := exec.Command("git", "diff", "--numstat", "HEAD", "--", parts[1])
		statsCmd.Dir = rootPath
		statsOut, _ := statsCmd.Output()
		if len(statsOut) > 0 {
			statsParts := strings.Fields(string(statsOut))
			if len(statsParts) >= 2 {
				fmt.Sscanf(statsParts[0], "%d", &change.Additions)
				fmt.Sscanf(statsParts[1], "%d", &change.Deletions)
			}
		}

		change.Domain, change.Component = mapSimpleToComponent(parts[1], system)
		changes = append(changes, change)
	}

	cmd = exec.Command("git", "ls-files", "--others", "--exclude-standard")
	cmd.Dir = rootPath
	output, _ = cmd.Output()
	scanner = bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		path := scanner.Text()
		if path == "" || strings.HasPrefix(path, ".architect/") {
			continue
		}
		change := SimpleChange{Path: path, Status: "A"}
		change.Domain, change.Component = mapSimpleToComponent(path, system)
		changes = append(changes, change)
	}

	return changes
}

func mapSimpleToComponent(path string, system *SimpleSystem) (string, string) {
	if system == nil {
		return "uncategorized", "uncategorized"
	}
	for domainName, domain := range system.Domains {
		for compName, comp := range domain.Components {
			for _, pattern := range comp.Files {
				pattern = strings.TrimSuffix(pattern, "/**")
				pattern = strings.TrimSuffix(pattern, "/*")
				if strings.HasPrefix(path, pattern) {
					return domainName, compName
				}
			}
		}
	}
	return "uncategorized", "uncategorized"
}

func groupSimpleByDomain(changes []SimpleChange) map[string]map[string][]SimpleChange {
	result := make(map[string]map[string][]SimpleChange)
	for _, c := range changes {
		if result[c.Domain] == nil {
			result[c.Domain] = make(map[string][]SimpleChange)
		}
		result[c.Domain][c.Component] = append(result[c.Domain][c.Component], c)
	}
	return result
}
