package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type ContainerListModel struct {
	table       table.Model
	containers  []api.Container
	selectedIdx int
	width       int
	height      int
}

func NewContainerListModel() *ContainerListModel {
	columns := []table.Column{
		{Title: "Name", Width: 30},
		{Title: "Status", Width: 15},
		{Title: "Image", Width: 50},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(ColorBorder).
		BorderBottom(true).
		Bold(true).
		Foreground(ColorPrimary)

	s.Selected = s.Selected.
		Foreground(ColorText).
		Background(ColorSecondary).
		Bold(true)

	t.SetStyles(s)

	return &ContainerListModel{
		table:       t,
		containers:  []api.Container{},
		selectedIdx: 0,
	}
}

// Init the submodel
func (m *ContainerListModel) Init() tea.Cmd {
    return nil
}

func (m *ContainerListModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.table.SetHeight(height - 5)
	
	// Auto size column widths
	nameWidth := 30
	statusWidth := 15
	imageWidth := width - nameWidth - statusWidth - 10
	
	if imageWidth < 20 {
		imageWidth = 20
	}
	
	m.table.SetColumns([]table.Column{
		{Title: "Name", Width: nameWidth},
		{Title: "Status", Width: statusWidth},
		{Title: "Image", Width: imageWidth},
	})
}

func (m *ContainerListModel) SetContainers(containers []api.Container) {
	m.containers = containers
	
	rows := make([]table.Row, len(containers))
	for i, c := range containers {
		status := m.formatStatus(c.Status)
		image := TruncateString(c.Image, 48)
		
		rows[i] = table.Row{
			c.Name,
			status,
			image,
		}
	}
	
	m.table.SetRows(rows)
	if len(rows) > 0 {
		m.table.SetCursor(0)
	}
}

func (m *ContainerListModel) formatStatus(status string) string {
	statusMap := map[string]string{
		"running":    "🟢 Running",
		"exited":     "🔴 Exited",
		"paused":     "🟡 Paused",
		"restarting": "🔄 Restarting",
		"created":    "⚪ Created",
	}
	
	statusLower := strings.ToLower(status)
	if s, ok := statusMap[statusLower]; ok {
		return s
	}
	return fmt.Sprintf("⚫ %s", status)
}

func (m *ContainerListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedIdx > 0 {
				m.selectedIdx--
			}
		case "down", "j":
			if m.selectedIdx < len(m.containers)-1 {
				m.selectedIdx++
			}
		}
	}
	
	m.table, cmd = m.table.Update(msg)
	m.selectedIdx = m.table.Cursor()
	
	return m, cmd
}

func (m *ContainerListModel) View() string {
	if len(m.containers) == 0 {
		return EmptyStyle.Render("No containers found. Press 'r' to refresh.")
	}

	tableView := BorderedBoxStyle.Render(m.table.View())
	help := HelpStyle.Render("↑/↓: navigate • enter: select • s: start • x: stop • t: restart • u: update • c: snapshot")

	return lipgloss.JoinVertical(
		lipgloss.Left,
		tableView,
		help,
	)
}

func (m *ContainerListModel) SelectedIndex() int {
	return m.selectedIdx
}

func (m *ContainerListModel) SelectedContainer() *api.Container {
	if m.selectedIdx >= 0 && m.selectedIdx < len(m.containers) {
		return &m.containers[m.selectedIdx]
	}
	return nil
}