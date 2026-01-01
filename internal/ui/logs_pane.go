package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type LogsPaneModel struct {
	viewport viewport.Model
	logs     *api.LogsResponse
	ready    bool
	width    int
	height   int
}

func NewLogsPaneModel() *LogsPaneModel {
	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(1, 2)

	return &LogsPaneModel{
		viewport: vp,
	}
}

// Init the submodel
func (m *LogsPaneModel) Init() tea.Cmd {
    return nil
}

func (m *LogsPaneModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport.Width = width - 6
	m.viewport.Height = height - 4
	m.ready = true
	
	if m.logs != nil {
		m.viewport.SetContent(m.renderLogs())
	}
}

func (m *LogsPaneModel) SetLogs(logs *api.LogsResponse) {
	m.logs = logs
	if m.ready {
		content := m.renderLogs()
		m.viewport.SetContent(content)
		// Auto-scroll to bottom
		m.viewport.GotoBottom()
	}
}

func (m *LogsPaneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "g":
			m.viewport.GotoTop()
		case "G":
			m.viewport.GotoBottom()
		}
	}
	
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *LogsPaneModel) View() string {
	if m.logs == nil {
		return EmptyStyle.Render("No logs available. Navigate to a container and press '3' to view logs.")
	}

	help := HelpStyle.Render("↑/↓: scroll • g/G: top/bottom • r: refresh")
	
	return lipgloss.JoinVertical(
		lipgloss.Left,
		m.viewport.View(),
		help,
	)
}

func (m *LogsPaneModel) renderLogs() string {
	if m.logs == nil || len(m.logs.Logs) == 0 {
		return EmptyStyle.Render("No logs available")
	}

	var b strings.Builder
	
	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		MarginBottom(1)
	
	b.WriteString(headerStyle.Render("📋 Container Logs: " + m.logs.Container))
	b.WriteString("\n\n")

	// Log lines
	logStyle := lipgloss.NewStyle().Foreground(ColorText)
	
	for _, line := range m.logs.Logs {
		if line == "" {
			continue
		}
		
		// Color based on log styles
		styledLine := m.styleLogLine(line)
		b.WriteString(logStyle.Render(styledLine))
		b.WriteString("\n")
	}

	return b.String()
}

func (m *LogsPaneModel) styleLogLine(line string) string {
	// Simple detection and styling
	lineLower := strings.ToLower(line)
	
	if strings.Contains(lineLower, "error") || strings.Contains(lineLower, "fatal") {
		return StatusStoppedStyle.Render(line)
	} else if strings.Contains(lineLower, "warn") || strings.Contains(lineLower, "warning") {
		return StatusPausedStyle.Render(line)
	} else if strings.Contains(lineLower, "info") {
		return BadgeInfoStyle.Render(line)
	} else if strings.Contains(lineLower, "debug") {
		return lipgloss.NewStyle().Foreground(ColorMuted).Render(line)
	}
	
	return line
}