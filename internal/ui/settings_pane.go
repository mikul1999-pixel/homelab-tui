package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type SettingsPaneModel struct {
	viewport viewport.Model
	config   *api.AutoUpdateConfig
	ready    bool
	width    int
	height   int
}

func NewSettingsPaneModel() *SettingsPaneModel {
	return &SettingsPaneModel{}
}

// Init the submodel
func (m *SettingsPaneModel) Init() tea.Cmd {
    return nil
}

func (m *SettingsPaneModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport = viewport.New(width-4, height-4)
	m.ready = true
	
	if m.config != nil {
		m.viewport.SetContent(m.renderSettings())
	}
}

func (m *SettingsPaneModel) SetAutoUpdateConfig(config *api.AutoUpdateConfig) {
	m.config = config
	if m.ready {
		m.viewport.SetContent(m.renderSettings())
	}
}

func (m *SettingsPaneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *SettingsPaneModel) View() string {
	if m.config == nil {
		return m.renderEmpty()
	}

	var b strings.Builder
	
	// Header
	b.WriteString(renderTabHeader(m.config.Container, "config settings"))
	b.WriteString("\n\n")
	
	// Viewport
	b.WriteString(m.viewport.View())
	
	return lipgloss.NewStyle().Padding(0, 0).Render(b.String())
}

func (m *SettingsPaneModel) renderSettings() string {
	if m.config == nil {
		return lipgloss.NewStyle().Foreground(ColorMuted).Render("No settings available")
	}

	var b strings.Builder
	
	b.WriteString(m.renderAutoUpdate())

	


	return b.String()
}

func (m *SettingsPaneModel) renderAutoUpdate() string {
    boxStyle := NoBorderBoxStyle.
        Padding(0, 1).
        Width((m.width - 8)/2)
    
    // conditional vars
    enabledStr := "[ ]"
    if m.config.Enabled {
        enabledStr = "[✓]"
    }
    
    checkOnlyStr := "Auto-update"
    if m.config.CheckOnly {
        checkOnlyStr = "Check only"
    }
    
    autoRollbackStr := "[ ]"
    if m.config.AutoRollback {
        autoRollbackStr = "[✓]"
    }
    
    lastCheckedStr := "Last checked: never"
    if m.config.LastChecked != nil {
        lastChecked := m.config.LastChecked.Format("2006-01-02 15:04:05")
        lastCheckedStr = fmt.Sprintf("Last checked: %s", lastChecked)
    }
    
    lastUpdatedStr := "Last updated: never"
    if m.config.LastUpdated != nil {
        lastUpdated := m.config.LastUpdated.Format("2006-01-02 15:04:05")
        lastUpdatedStr = fmt.Sprintf("Last updated: %s", lastUpdated)
    }
    
	// build the slice
    lines := []string{
        SectionTitleStyle.Render("━━━━━━━━━━━━━━ Auto-Update ━━━━━━━━━━━━━━━━━"),
        lipgloss.NewStyle().Padding(0, 2).Render(
            fmt.Sprintf("%s %s", LabelStyle.Render("Status:"), ValueStyle.Render(enabledStr+" Enabled"))),
        lipgloss.NewStyle().Padding(0, 2).Render(
            fmt.Sprintf("%s %s", LabelStyle.Render("Check interval:"), ValueStyle.Render(fmt.Sprintf("%d hours", m.config.CheckIntervalHours)))),
        lipgloss.NewStyle().Padding(0, 2).Render(
            fmt.Sprintf("%s %s", LabelStyle.Render("Mode:"), ValueStyle.Render(checkOnlyStr))),
        lipgloss.NewStyle().Padding(0, 2).Render(
            fmt.Sprintf("%s %s", LabelStyle.Render("Auto-rollback:"), ValueStyle.Render(autoRollbackStr+" If health check fails"))),
        lipgloss.NewStyle().Padding(0, 2).Render(
            fmt.Sprintf("%s %s", LabelStyle.Render("Health check:"), ValueStyle.Render(fmt.Sprintf("%d seconds after update", m.config.HealthCheckDuration)))),
        "",
        lipgloss.NewStyle().Padding(0, 2).Foreground(ColorMuted).Render(lastCheckedStr),
        lipgloss.NewStyle().Padding(0, 2).Foreground(ColorMuted).Render(lastUpdatedStr),
        "",
        lipgloss.NewStyle().Padding(0, 2).Foreground(ColorMuted).Render("[Edit features coming soon]"),
    }
    
    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *SettingsPaneModel) renderEmpty() string {
	emptyStyle := EmptyStyle.
		Width(m.width).
		Height(m.height)
	
	return emptyStyle.Render("Select a container to view settings")
}