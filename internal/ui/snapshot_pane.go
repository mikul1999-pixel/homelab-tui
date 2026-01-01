package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type SnapshotPaneModel struct {
	table       table.Model
	snapshots   []api.Snapshot
	selectedIdx int
	width       int
	height      int
}

func NewSnapshotPaneModel() *SnapshotPaneModel {
	columns := []table.Column{
		{Title: "ID", Width: 8},
		{Title: "Container", Width: 25},
		{Title: "Image", Width: 40},
		{Title: "Action", Width: 12},
		{Title: "Timestamp", Width: 20},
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

	return &SnapshotPaneModel{
		table:       t,
		snapshots:   []api.Snapshot{},
		selectedIdx: 0,
	}
}

// Init the submodel
func (m *SnapshotPaneModel) Init() tea.Cmd {
    return nil
}

func (m *SnapshotPaneModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.table.SetHeight(height - 5)
	
	// Auto size column widths
	idWidth := 8
	containerWidth := 25
	actionWidth := 12
	timestampWidth := 20
	imageWidth := width - idWidth - containerWidth - actionWidth - timestampWidth - 10
	
	if imageWidth < 20 {
		imageWidth = 20
	}
	
	m.table.SetColumns([]table.Column{
		{Title: "ID", Width: idWidth},
		{Title: "Container", Width: containerWidth},
		{Title: "Image", Width: imageWidth},
		{Title: "Action", Width: actionWidth},
		{Title: "Timestamp", Width: timestampWidth},
	})
}

func (m *SnapshotPaneModel) SetSnapshots(snapshots []api.Snapshot) {
	m.snapshots = snapshots
	
	rows := make([]table.Row, len(snapshots))
	for i, s := range snapshots {
		timestamp := s.Timestamp.Format("2006-01-02 15:04")
		action := m.formatAction(s.Action)
		image := TruncateString(s.ImageVersion, 38)
		
		rows[i] = table.Row{
			fmt.Sprintf("%d", s.ID),
			s.ContainerName,
			image,
			action,
			timestamp,
		}
	}
	
	m.table.SetRows(rows)
	if len(rows) > 0 {
		m.table.SetCursor(0)
	}
}

func (m *SnapshotPaneModel) formatAction(action string) string {
	actionMap := map[string]string{
		"snapshot": "📸 Snapshot",
		"update":   "⬆️ Update",
		"rollback": "↩️ Rollback",
	}
	
	if formatted, ok := actionMap[action]; ok {
		return formatted
	}
	return action
}

func (m *SnapshotPaneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedIdx > 0 {
				m.selectedIdx--
			}
		case "down", "j":
			if m.selectedIdx < len(m.snapshots)-1 {
				m.selectedIdx++
			}
		}
	}
	
	m.table, cmd = m.table.Update(msg)
	m.selectedIdx = m.table.Cursor()
	
	return m, cmd
}

func (m *SnapshotPaneModel) View() string {
	if len(m.snapshots) == 0 {
		return EmptyStyle.Render("No snapshots found. Create a snapshot with 'c' when viewing a container.")
	}

	tableView := BorderedBoxStyle.Render(m.table.View())
	help := HelpStyle.Render("↑/↓: navigate • d: delete snapshot • enter: view details")

	return lipgloss.JoinVertical(
		lipgloss.Left,
		tableView,
		help,
	)
}

func (m *SnapshotPaneModel) SelectedSnapshot() *api.Snapshot {
	if m.selectedIdx >= 0 && m.selectedIdx < len(m.snapshots) {
		return &m.snapshots[m.selectedIdx]
	}
	return nil
}