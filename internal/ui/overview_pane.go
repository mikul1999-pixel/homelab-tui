package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type OverviewPaneModel struct {
	// containers  []api.Container
	health  *api.HealthStatus
	details *api.ContainerDetails
	stats   *api.ContainerStats
	width   int
	height  int
}

func NewOverviewPaneModel() *OverviewPaneModel {
	return &OverviewPaneModel{}
}

// Init the submodel
func (m *OverviewPaneModel) Init() tea.Cmd {
    return nil
}

func (m *OverviewPaneModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *OverviewPaneModel) SetHealth(health *api.HealthStatus) {
	m.health = health
}

func (m *OverviewPaneModel) SetDetails(details *api.ContainerDetails) {
	m.details = details
}

func (m *OverviewPaneModel) SetStats(stats *api.ContainerStats) {
	m.stats = stats
}

func (m *OverviewPaneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m *OverviewPaneModel) View() string {
	if m.details == nil {
		return m.renderEmpty()
	}

	var b strings.Builder
	
	// Container header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorText).
		Padding(0, 0).
		MarginTop(1).
		Width(m.width - 2)

	subheaderStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorMuted).
		Padding(0, 0).
		MarginTop(0).
		Width(m.width - 2)
	
	header := fmt.Sprintf("service: %s", m.details.Name)
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	hostURL := fmt.Sprintf("hosted: localhost:%s", m.details.GetIPv4HostPort())
	b.WriteString(subheaderStyle.Render(hostURL))
	b.WriteString("\n")

	imageRepo := fmt.Sprintf("repo: %s", api.ExtractRepo(m.details.Image))
	b.WriteString(subheaderStyle.Render(imageRepo))
	b.WriteString("\n")

	imageID := fmt.Sprintf("digest: %s", m.details.ImageID)
	b.WriteString(subheaderStyle.Render(imageID))
	b.WriteString("\n")

	statusText := m.formatStatus(m.details.Status)
	b.WriteString(statusText)
	b.WriteString("\n")
	
	healthStatus := m.formatHealthStatus(m.health.OverallHealthy)
	b.WriteString(subheaderStyle.Render(healthStatus))
	b.WriteString("\n\n")
	
	// Two column layout
	leftColumn := m.renderQuickActions()
	rightColumn := m.renderResourceUsage()
	
	columns := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftColumn,
		rightColumn,
	)
	b.WriteString(columns)
	b.WriteString("\n")
	
	// Network section
	b.WriteString(m.renderNetwork())
	b.WriteString("\n")
	
	// Info section
	b.WriteString(m.renderInfo())
	
	// Wrap in container
	contentStyle := lipgloss.NewStyle().
		Padding(0, 1).
		Width(m.width).
		Height(m.height)
	
	return contentStyle.Render(b.String())
}

func (m *OverviewPaneModel) renderQuickActions() string {
    boxStyle := BorderedBoxStyle.
        Padding(0, 1).
        Width((m.width - 8) / 2)

    lines := []string{
        SectionTitleStyle.Render("Quick Actions"),
        LabelStyle.Render("[r] ") + ValueStyle.Render("Restart"),
        LabelStyle.Render("[x] ") + ValueStyle.Render("Stop"),
        LabelStyle.Render("[u] ") + ValueStyle.Render("Update"),
        LabelStyle.Render("[c] ") + ValueStyle.Render("Snapshot"),
    }

    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *OverviewPaneModel) renderResourceUsage() string {
    boxStyle := BorderedBoxStyle.
        Padding(0, 0).
        Width((m.width - 8) / 2)

    lines := []string{
        SectionTitleStyle.Render("Resource Usage (Live)"),
    }
    if m.stats != nil {
        // CPU
        lines = append(lines,
            LabelStyle.Render("CPU    ")+
                RenderProgressBar(m.stats.CPUPercent, 100, 15)+
                ValueStyle.Render(fmt.Sprintf(" %.1f%%", m.stats.CPUPercent)),
        )
        // Memory
        lines = append(lines,
            LabelStyle.Render("Memory ")+
                RenderProgressBar(m.stats.Memory.Percent, 100, 15)+
                ValueStyle.Render(fmt.Sprintf(" %.0f/%.0f MB", m.stats.Memory.UsageMB, m.stats.Memory.LimitMB)),
        )
		lines = append(lines, " ")
        // Network
        lines = append(lines,
            LabelStyle.Render(fmt.Sprintf("Network ↓%.1f MB ↑%.1f GB",
                m.stats.Network.RxMB,
                m.stats.Network.TxMB/1024)),
        )
        // Disk
        if m.stats.BlockIO.ReadMB > 0 || m.stats.BlockIO.WriteMB > 0 {
            lines = append(lines,
                LabelStyle.Render(fmt.Sprintf("Disk I/O R:%.0fMB W:%.0fMB",
                    m.stats.BlockIO.ReadMB,
                    m.stats.BlockIO.WriteMB)),
            )
        }
    } else {
        lines = append(lines,
            lipgloss.NewStyle().Foreground(ColorMuted).Render("Loading stats..."),
        )
    }
    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *OverviewPaneModel) renderNetwork() string {
    boxStyle := BorderedBoxStyle.
        Padding(0, 0).
        Width(m.width - 8)

    lines := []string{
        SectionTitleStyle.Render("Network"),
    }
    // Ports
    if len(m.details.Ports) > 0 {
        portStrs := []string{}
        for containerPort, bindings := range m.details.Ports {
            for _, binding := range bindings {
                if binding.HostPort != "" {
                    portStrs = append(portStrs, fmt.Sprintf("%s → %s", binding.HostPort, containerPort))
                }
            }
        }

        lines = append(lines,
            LabelStyle.Render("Ports: ")+
                ValueStyle.Render(strings.Join(portStrs, ", ")),
        )
    }
    // Networks
    if len(m.details.Networks) > 0 {
        lines = append(lines,
            LabelStyle.Render("Networks: ")+
                ValueStyle.Render(strings.Join(m.details.Networks, ", ")),
        )
    }
    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *OverviewPaneModel) renderInfo() string {
    boxStyle := BorderedBoxStyle.
        Padding(0, 0).
        Width(m.width - 8)

    lines := []string{
        SectionTitleStyle.Render("Info"),
        LabelStyle.Render("Image: ") + ValueStyle.Render(m.details.Image),
    }
    if m.details.CurrentTag != "" {
        lines = append(lines,
            LabelStyle.Render("Tag: ") + ValueStyle.Render(m.details.CurrentTag),
        )
    }
    if m.details.ComposeProject != "" {
        lines = append(lines,
            LabelStyle.Render("Compose: ") + ValueStyle.Render(m.details.ComposeProject),
        )
    }
    lines = append(lines,
        LabelStyle.Render("Restart: ") + ValueStyle.Render(m.details.RestartPolicy.Name),
    )
    return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m *OverviewPaneModel) renderEmpty() string {
	emptyStyle := EmptyStyle.
			Width(m.width).
			Height(m.height)
	
	return emptyStyle.Render("Select a container to view overview")
}

func (m *OverviewPaneModel) formatStatus(status string) string {
	switch strings.ToLower(status) {
	case "running":
		return StatusRunningStyle.Render("[✓] Running")
	case "exited":
		return StatusStoppedStyle.Render("[x] Exited")
	case "paused":
		return StatusPausedStyle.Render("[ ] Paused")
	default:
		return ValueStyle.Render(fmt.Sprintf("[ ] %s", status))
	}
}

func (m *OverviewPaneModel) formatHealthStatus(health bool) string {
	switch health {
	case true:
		return StatusRunningStyle.Render("[✓] Healthy")
	case false:
		return StatusStoppedStyle.Render("[x] Unhealthy")
	default:
		return StatusPausedStyle.Render("[ ] Other")
	}
}