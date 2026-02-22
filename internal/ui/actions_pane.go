package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type ActionsPaneModel struct {
	viewport viewport.Model
	details  *api.ContainerDetails
	ready    bool
	width    int
	height   int

	// Other panes models
	containerList *CompactListModel
}

func NewActionsPaneModel() *ActionsPaneModel {
	return &ActionsPaneModel{}
}

// Init the submodel
func (m *ActionsPaneModel) Init() tea.Cmd {
    return nil
}

func (m *ActionsPaneModel) SetSize(width, height int) {
    m.width = width
    m.height = height
    m.viewport = viewport.New(width-4, height-2)
    
    m.viewport.Style = lipgloss.NewStyle().
        Background(ColorBgDark).		
		Padding(0)
    
    m.ready = true
    
    if m.details != nil {
        m.viewport.SetContent(m.renderContent())
    }
}

func (m *ActionsPaneModel) SetDetails(details *api.ContainerDetails) {
	m.details = details
	if m.ready {
		m.viewport.SetContent(m.renderContent())
	}
}

func (m *ActionsPaneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *ActionsPaneModel) View() string {
    if m.details == nil {
        return m.renderEmpty()
    }
    
    return lipgloss.NewStyle().
        Background(ColorBgDark).
        Width(m.width).
        Height(m.height).
        Render(m.viewport.View())
}

func (m *ActionsPaneModel) renderContent() string {
	var b strings.Builder
	
	// Header
	b.WriteString(renderTabHeader(m.details.Name, "control center"))
	b.WriteString("\n\n")

	// Grid layout
	control := m.renderControl()
	update := m.renderUpdates()
	snapshot := m.renderSnapshots()
	advanced := m.renderAdvanced()

	rowOne := lipgloss.JoinHorizontal(
		lipgloss.Top,
		control,
		update,
	)
	rowTwo := lipgloss.JoinHorizontal(
		lipgloss.Top,
		snapshot,
		advanced,
	)
	fullGrid := lipgloss.JoinVertical(
		lipgloss.Left,
		rowOne,
		"\n\n",
		rowTwo,
	)
	b.WriteString(fullGrid)

	
	return b.String()
}

func (m *ActionsPaneModel) renderControl() string {
    boxStyle := NoBorderBoxStyle.
        Padding(0, 1).
        Width((m.width - 8)/2)

    lines := []string{
        SectionTitleStyle.Render("━━━━━━━━━━━━━━ Container Control ━━━━━━━━━━━━━━"),
        LabelStyle.Render("[s] ") + ValueStyle.Render("Start Container"),
        LabelStyle.Render("[x] ") + ValueStyle.Render("Stop Container"),
        LabelStyle.Render("[v] ") + ValueStyle.Render("Restart Container"),
        LabelStyle.Render("[k] ") + ValueStyle.Render("Kill Container (force)"),
		LabelStyle.Render("[p] ") + ValueStyle.Render("Pause / Resume"),
    }

    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *ActionsPaneModel) renderUpdates() string {
    boxStyle := NoBorderBoxStyle.
        Padding(0, 1).
        Width((m.width - 8)/2)

    lines := []string{
        SectionTitleStyle.Render("━━━━━━━━━━━━━━━━ Updates ━━━━━━━━━━━━━━━━━━━"),
		lipgloss.NewStyle().
			Padding(0, 0).
			Render(
			fmt.Sprintf("%s %s", LabelStyle.Render("Current:"), ValueStyle.Render(m.details.Image))),
		lipgloss.NewStyle().
			Padding(0, 0).
			Render(
			fmt.Sprintf("%s %s", LabelStyle.Render("Status:"), ValueStyle.Render("✓ Up to date"))),

        LabelStyle.Render("[u] ") + ValueStyle.Render("Check for Updates"),
        LabelStyle.Render("[U] ") + ValueStyle.Render("Force Update"),
        LabelStyle.Render("[r] ") + ValueStyle.Render("Change Version Tag"),
    }

    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *ActionsPaneModel) renderSnapshots() string {
    boxStyle := NoBorderBoxStyle.
        Padding(0, 1).
        Width((m.width - 8)/2)

    lines := []string{
        SectionTitleStyle.Render("━━━━━━━━━━━━━━━ Snapshots ━━━━━━━━━━━━━━━━━"),
        LabelStyle.Render("[c] ") + ValueStyle.Render("Create Snapshot Now"),
        LabelStyle.Render("[b] ") + ValueStyle.Render("Browse Snapshots"),
        LabelStyle.Render("[R] ") + ValueStyle.Render("Rollback to Snapshot"),
    }

    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *ActionsPaneModel) renderAdvanced() string {
    boxStyle := NoBorderBoxStyle.
        Padding(0, 1).
        Width((m.width - 8)/2)

    lines := []string{
        SectionTitleStyle.Render("━━━━━━━━━━━━━━━━ Advanced ━━━━━━━━━━━━━━━━━"),
        LabelStyle.Render("[e] ") + ValueStyle.Render("View/Edit Environment Variables"),
        LabelStyle.Render("[d] ") + ValueStyle.Render("View Docker Compose Config"),
        LabelStyle.Render("[i] ") + ValueStyle.Render("Inspect Container (full JSON)"),
        LabelStyle.Render("[l] ") + ValueStyle.Render("Open Shell/Exec"),
        LabelStyle.Render("[X] ") + ValueStyle.Render("Remove Container (destructive!)"),	

    }

    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *ActionsPaneModel) renderEmpty() string {
	emptyStyle := EmptyStyle.
		Width(m.width).
		Height(m.height)
	
	return emptyStyle.Render("Select a container to view actions")
}