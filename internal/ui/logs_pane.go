package ui

import (
	"strings"
	"fmt"
	"strconv"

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
	return &LogsPaneModel{}
}

// Init the submodel
func (m *LogsPaneModel) Init() tea.Cmd {
    return nil
}

func (m *LogsPaneModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport = viewport.New(width-4, height-4)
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
		return m.renderEmpty()
	}

	var b strings.Builder
	
	// Header
	b.WriteString(renderTabHeader(m.logs.Container, "container logs"))
	b.WriteString("\n")
	
	// Viewport
	b.WriteString(lipgloss.NewStyle().PaddingLeft(1).Render(m.viewport.View()))
	
	// Help
	b.WriteString("\n")
	help := HelpStyle.Render("↑/↓: scroll • g/G: top/bottom • r: refresh")
	b.WriteString(help)
	
	return lipgloss.NewStyle().Padding(0, 0).Render(b.String())
}

func (m *LogsPaneModel) renderLogs() string {
	if m.logs == nil || len(m.logs.Logs) == 0 {
		return lipgloss.NewStyle().Foreground(ColorMuted).Render("No logs available")
	}

	var b strings.Builder
	
	for idx, line := range m.logs.Logs {
		if line == "" {
			continue
		}
		
		rowHeader := LabelStyle.Render("[" + strconv.Itoa(idx) + "]")
		styledLine := m.styleLogLine(line)
		b.WriteString(fmt.Sprintf(" %s  %s", rowHeader, styledLine))
		b.WriteString("\n\n")
	}

	return b.String()
}

func (m *LogsPaneModel) styleLogLine(line string) string {
	lineLower := strings.ToLower(line)
	lineStyle := lipgloss.NewStyle()
	
	if strings.Contains(lineLower, "error") || strings.Contains(lineLower, "fatal") {
		lineStyle = StatusStoppedStyle
	} else if strings.Contains(lineLower, "warn") || strings.Contains(lineLower, "warning") {
		lineStyle = StatusPausedStyle
	} else if strings.Contains(lineLower, "debug") {
		lineStyle = lineStyle.Foreground(ColorMuted)
	}
	
	return lineStyle.Render(line)
}

func (m *LogsPaneModel) renderEmpty() string {
	emptyStyle := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Width(m.width).
		Height(m.height).
		Align(lipgloss.Center, lipgloss.Center)
	
	return emptyStyle.Render("Select a container and press '3' to view logs")
}