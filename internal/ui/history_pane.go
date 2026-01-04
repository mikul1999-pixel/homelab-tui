package ui

import (
	"fmt"
	"strings"
	"strconv"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type HistoryPaneModel struct {
	viewport viewport.Model
	history  *api.HistoryResponse
	ready    bool
	width    int
	height   int
}

func NewHistoryPaneModel() *HistoryPaneModel {
	return &HistoryPaneModel{}
}

// Init the submodel
func (m *HistoryPaneModel) Init() tea.Cmd {
    return nil
}

func (m *HistoryPaneModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport = viewport.New(width-4, height-4)
	m.ready = true
	
	if m.history != nil {
		m.viewport.SetContent(m.renderHistory())
	}
}

func (m *HistoryPaneModel) SetHistory(history *api.HistoryResponse) {
	m.history = history
	if m.ready {
		m.viewport.SetContent(m.renderHistory())
	}
}

func (m *HistoryPaneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *HistoryPaneModel) View() string {
	if m.history == nil {
		return m.renderEmpty()
	}

	var b strings.Builder
	
	// Header
	b.WriteString(renderTabHeader(m.history.Container, "snapshot history"))
	
	subHeader := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Padding(0, 2).
		Render("• showing 30d")
	b.WriteString(subHeader)
	b.WriteString("\n\n")
	
	// Viewport
	b.WriteString(m.viewport.View())
	
	return lipgloss.NewStyle().Padding(0, 0).Render(b.String())
}

func (m *HistoryPaneModel) renderHistory() string {
	if m.history == nil || len(m.history.History) == 0 {
		return lipgloss.NewStyle().Foreground(ColorMuted).Render("No history available")
	}

	var b strings.Builder
	
	sectionStyle := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Padding(0, 1).
		Bold(true)
	
	b.WriteString(sectionStyle.Render("━━━━━━━━━━━━━━━━ Recent Events ━━━━━━━━━━━━━━━━"))
	b.WriteString("\n\n")
	
	for _, entry := range m.history.History {
		idStr := strconv.Itoa(entry.ID)
		snapshotID := LabelStyle.Render("[" + idStr + "]")
		timestamp := entry.Timestamp.Time.Format("2006-01-02 15:04")
		icon := m.getActionIcon(entry.Action)
		action := m.formatAction(entry.Action)
		
		// Event header
		eventHeader := lipgloss.NewStyle().Padding(0, 1).Bold(true).Render(
			fmt.Sprintf("%s %s %s  %s", snapshotID, icon, action, timestamp))
		b.WriteString(eventHeader)
		b.WriteString("\n")
		
		// Event details
		detailStyle := lipgloss.NewStyle().
			Foreground(ColorMuted).
			Padding(0, 3)
		
		imageTag := TruncateString(api.ExtractTag(entry.ImageVersion), 10)
		imageDigest := TruncateString(api.ExtractTagOrDigest(entry.ImageDigest), 30)

		imageIndent := strings.Repeat(" ", len(idStr)+5)

		b.WriteString(detailStyle.Render(fmt.Sprintf("%s%s • %s", imageIndent, imageTag, imageDigest)))
		b.WriteString("\n\n")
	}

	return b.String()
}

func (m *HistoryPaneModel) getActionIcon(action string) string {
    action = strings.ToLower(action)

    // Base icons
    iconMap := map[string]string{
        "update":   "[U]",
        "snapshot": "[S]",
        "rollback": "[R]",
        "start":    "[s]",
        "stop":     "[x]",
        "restart":  "[r]",
    }
    // Color styles
    styleMap := map[string]lipgloss.Style{
        "update":   lipgloss.NewStyle().Foreground(ColorSuccess),
        "snapshot": lipgloss.NewStyle().Foreground(ColorAccent),
        "rollback": lipgloss.NewStyle().Foreground(ColorWarning),
    }

    icon, ok := iconMap[action]
    if !ok {
        return "•"
    }

    if style, ok := styleMap[action]; ok {
        return style.Render(icon)
    }

    return icon
}


func (m *HistoryPaneModel) formatAction(action string) string {
	return strings.Title(strings.ToLower(action))
}

func (m *HistoryPaneModel) renderEmpty() string {
	emptyStyle := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Width(m.width).
		Height(m.height).
		Align(lipgloss.Center, lipgloss.Center)
	
	return emptyStyle.Render("Select a container to view history")
}