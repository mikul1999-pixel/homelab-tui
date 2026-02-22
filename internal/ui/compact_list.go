package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type CompactListModel struct {
	containers  []api.Container
	selectedIdx int
	scrollOffset int
	width       int
	height      int
}

func NewCompactListModel() *CompactListModel {
	return &CompactListModel{
		containers:   []api.Container{},
		selectedIdx:  0,
		scrollOffset: 0,
	}
}

// Init the submodel
func (m *CompactListModel) Init() tea.Cmd {
    return nil
}

func (m *CompactListModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *CompactListModel) SetContainers(containers []api.Container) {
	m.containers = containers
	if m.selectedIdx >= len(containers) {
		m.selectedIdx = len(containers) - 1
	}
	if m.selectedIdx < 0 {
		m.selectedIdx = 0
	}
}

func (m *CompactListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedIdx > 0 {
				m.selectedIdx--
				m.ensureVisible()
			}
		case "down", "j":
			if m.selectedIdx < len(m.containers)-1 {
				m.selectedIdx++
				m.ensureVisible()
			}
		case "home", "g":
			m.selectedIdx = 0
			m.scrollOffset = 0
		case "end", "G":
			m.selectedIdx = len(m.containers) - 1
			m.ensureVisible()
		}
	}
	
	return m, nil
}

func (m *CompactListModel) ensureVisible() {
	visibleLines := m.height - 20 // Account for header and footer
	
	// Scroll down if needed
	if m.selectedIdx >= m.scrollOffset+visibleLines {
		m.scrollOffset = m.selectedIdx - visibleLines + 1
	}
	
	// Scroll up if needed
	if m.selectedIdx < m.scrollOffset {
		m.scrollOffset = m.selectedIdx
	}
}

func (m *CompactListModel) View() string {
	if len(m.containers) == 0 {
		return m.renderEmpty()
	}

	var b strings.Builder
	
	// Header
	headerStyle := ContainerHeaderStyle.
		Width(m.width)
	
	b.WriteString(headerStyle.Render("Containers"))
	b.WriteString("\n")
	
	// Calculate visible range
	visibleLines := m.height - 20
	endIdx := m.scrollOffset + visibleLines
	if endIdx > len(m.containers) {
		endIdx = len(m.containers)
	}
	
	// Container list
	for i := m.scrollOffset; i < endIdx; i++ {
		container := m.containers[i]
		b.WriteString(m.renderContainerRow(container, i == m.selectedIdx))
		b.WriteString("\n")
	}
	
	// Footer with count
	footerStyle := ContainerFooterStyle.
		Width(m.width)
	
	totalCount := fmt.Sprintf("%d total", len(m.containers))
	navHint := "↑↓ j/k"
	footer := fmt.Sprintf("%s\n%s", totalCount, navHint)
	b.WriteString(footerStyle.Render(footer))
	
	// Add border around entire list
	listStyle := ContainerPaneStyle.
		Width(m.width).
		Height(m.height-8)
	
	return listStyle.Render(b.String())
}

func (m *CompactListModel) renderContainerRow(container api.Container, selected bool) string {
	// Status dot
	defaultDot := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Background(ColorBgDark).
		Render("-")
	statusDot := m.getStatusDot(container.Status)
	
	// Container name (truncated)
	name := TruncateString(container.Name, m.width-2)

	// Whitespace
	gap := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Background(ColorBgDark).
		Render(" ")
	
	var style lipgloss.Style
	if selected {
		style = SelectedContainerStyle.
			MarginBottom(1).
			Width(m.width - 3)
		
		return statusDot + gap + style.Render(name)
	}
	
	style = DefaultContainerStyle.
		MarginBottom(1).
		Width(m.width - 3)
	
	return defaultDot + gap + style.Render(name)
}

func (m *CompactListModel) getStatusDot(status string) string {
	statusLower := strings.ToLower(status)
	switch statusLower {
	case "running":
		return StatusRunningStyle.Render("•")
	case "exited":
		return StatusStoppedStyle.Render("x")
	case "paused":
		return StatusPausedStyle.Render("•")
	case "restarting":
		return StatusRunningStyle.Render("•")
	default:
		return StatusRunningStyle.Render("•")
	}
}

func (m *CompactListModel) renderEmpty() string {
	emptyStyle := EmptyStyle.
			Width(m.width).
			Height(m.height)
	
	return emptyStyle.Render("No containers\nPress 'r'\nto refresh")
}

func (m *CompactListModel) SelectedIndex() int {
	return m.selectedIdx
}

func (m *CompactListModel) SelectedContainer() *api.Container {
	if m.selectedIdx >= 0 && m.selectedIdx < len(m.containers) {
		return &m.containers[m.selectedIdx]
	}
	return nil
}




// Other container helpers

func renderTabHeader(containerStr string, titleStr string) string {
	// Header
	tabTitleStyle := TabTitleStyle
	tabContainerStyle := TabContainerStyle
	
	headerTitle := tabTitleStyle.Render(fmt.Sprintf(" %s ", titleStr))
	headerContainer := tabContainerStyle.Render(fmt.Sprintf("<%s>", containerStr))

	headerFull := lipgloss.JoinHorizontal(
		lipgloss.Top,
		headerTitle,
		headerContainer,
	)

	return headerFull
}