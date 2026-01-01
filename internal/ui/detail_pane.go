package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

type DetailPaneModel struct {
	viewport viewport.Model
	details  *api.ContainerDetails
	stats    *api.ContainerStats
	history  *api.HistoryResponse
	ready    bool
	width    int
	height   int
}

func NewDetailPaneModel() *DetailPaneModel {
	vp := viewport.New(80, 20)
	return &DetailPaneModel{
		viewport: vp,
	}
}

// Init the submodel
func (m *DetailPaneModel) Init() tea.Cmd {
    return nil
}

func (m *DetailPaneModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport.Width = width - 4
	m.viewport.Height = height - 2
	m.ready = true
	
	if m.details != nil {
		m.viewport.SetContent(m.renderDetails())
	}
}

func (m *DetailPaneModel) SetDetails(details *api.ContainerDetails) {
	m.details = details
	if m.ready {
		m.viewport.SetContent(m.renderDetails())
	}
}

func (m *DetailPaneModel) SetStats(stats *api.ContainerStats) {
	m.stats = stats
	if m.ready {
		m.viewport.SetContent(m.renderDetails())
	}
}

func (m *DetailPaneModel) SetHistory(history *api.HistoryResponse) {
	m.history = history
	if m.ready {
		m.viewport.SetContent(m.renderDetails())
	}
}

func (m *DetailPaneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *DetailPaneModel) View() string {
	if m.details == nil {
		return EmptyStyle.Render("Select a container to view details")
	}

	return m.viewport.View()
}

func (m *DetailPaneModel) renderDetails() string {
	if m.details == nil {
		return ""
	}

	var b strings.Builder

	// Container Info
	b.WriteString(SectionTitleStyle.Render(fmt.Sprintf("📦 %s", m.details.Name)))
	b.WriteString("\n\n")

	b.WriteString(LabelStyle.Render("Image: "))
	b.WriteString(ValueStyle.Render(m.details.Image))
	b.WriteString("\n")

	b.WriteString(LabelStyle.Render("Status: "))
	b.WriteString(m.formatStatus(m.details.Status))
	b.WriteString("\n")

	if m.details.CurrentTag != "" {
		b.WriteString(LabelStyle.Render("Tag: "))
		b.WriteString(ValueStyle.Render(m.details.CurrentTag))
		b.WriteString("\n")
	}

	if m.details.ComposeProject != "" {
		b.WriteString(LabelStyle.Render("Compose Project: "))
		b.WriteString(ValueStyle.Render(m.details.ComposeProject))
		b.WriteString("\n")
	}

	// Ports
	if len(m.details.Ports) > 0 {
		b.WriteString("\n")
		b.WriteString(SectionTitleStyle.Render("🔌 Ports"))
		b.WriteString("\n")
		for containerPort, bindings := range m.details.Ports {
			for _, binding := range bindings {
				hostPort := binding.HostPort
				if hostPort == "" {
					hostPort = "-"
				}
				b.WriteString(fmt.Sprintf("  %s → %s\n", hostPort, containerPort))
			}
		}
	}

	// Networks
	if len(m.details.Networks) > 0 {
		b.WriteString("\n")
		b.WriteString(SectionTitleStyle.Render("🌐 Networks"))
		b.WriteString("\n")
		for _, network := range m.details.Networks {
			b.WriteString(fmt.Sprintf("  • %s\n", network))
		}
	}

	// Restart Policy
	b.WriteString("\n")
	b.WriteString(SectionTitleStyle.Render("🔄 Restart Policy"))
	b.WriteString("\n")
	b.WriteString(LabelStyle.Render("Policy: "))
	b.WriteString(ValueStyle.Render(m.details.RestartPolicy.Name))
	b.WriteString("\n")

	// Stats
	if m.stats != nil {
		b.WriteString("\n")
		b.WriteString(SectionTitleStyle.Render("📊 Resource Usage"))
		b.WriteString("\n\n")

		// CPU
		b.WriteString(LabelStyle.Render("CPU: "))
		b.WriteString(RenderProgressBar(m.stats.CPUPercent, 100, 20))
		b.WriteString(ValueStyle.Render(fmt.Sprintf(" %.2f%%\n", m.stats.CPUPercent)))

		// Memory
		memPercent := m.stats.Memory.Percent
		b.WriteString(LabelStyle.Render("Memory: "))
		b.WriteString(RenderProgressBar(memPercent, 100, 20))
		b.WriteString(ValueStyle.Render(fmt.Sprintf(" %.2f%% (%.1f MB / %.1f MB)\n",
			memPercent,
			m.stats.Memory.UsageMB,
			m.stats.Memory.LimitMB)))

		// Network
		b.WriteString("\n")
		b.WriteString(LabelStyle.Render("Network Rx: "))
		b.WriteString(ValueStyle.Render(fmt.Sprintf("%.2f MB\n", m.stats.Network.RxMB)))

		b.WriteString(LabelStyle.Render("Network Tx: "))
		b.WriteString(ValueStyle.Render(fmt.Sprintf("%.2f MB\n", m.stats.Network.TxMB)))

		// Block I/O
		if m.stats.BlockIO.ReadMB > 0 || m.stats.BlockIO.WriteMB > 0 {
			b.WriteString("\n")
			b.WriteString(LabelStyle.Render("Disk Read: "))
			b.WriteString(ValueStyle.Render(fmt.Sprintf("%.2f MB\n", m.stats.BlockIO.ReadMB)))

			b.WriteString(LabelStyle.Render("Disk Write: "))
			b.WriteString(ValueStyle.Render(fmt.Sprintf("%.2f MB\n", m.stats.BlockIO.WriteMB)))
		}
	}

	// History
	if m.history != nil && len(m.history.History) > 0 {
		b.WriteString("\n")
		b.WriteString(SectionTitleStyle.Render("📜 Recent History"))
		b.WriteString("\n")
		
		// Show last 5
		count := 5
		if len(m.history.History) < count {
			count = len(m.history.History)
		}
		
		for i := 0; i < count; i++ {
			entry := m.history.History[i]
			timestamp := entry.Timestamp.Format("2006-01-02 15:04:05")
			action := m.formatAction(entry.Action)
			b.WriteString(fmt.Sprintf("  %s  %s  %s\n", 
				ValueStyle.Render(timestamp),
				action,
				ValueStyle.Render(TruncateString(entry.ImageVersion, 40))))
		}
	}

	// Actions
	b.WriteString("\n")
	b.WriteString(SectionTitleStyle.Render("⚡ Actions"))
	b.WriteString("\n")
	helpStyle := lipgloss.NewStyle().Foreground(ColorMuted)
	b.WriteString(helpStyle.Render("s: start • x: stop • t: restart • u: update • c: snapshot"))

	return b.String()
}

func (m *DetailPaneModel) formatStatus(status string) string {
	switch strings.ToLower(status) {
	case "running":
		return StatusRunningStyle.Render("🟢 Running")
	case "exited":
		return StatusStoppedStyle.Render("🔴 Exited")
	case "paused":
		return StatusPausedStyle.Render("🟡 Paused")
	default:
		return ValueStyle.Render(fmt.Sprintf("⚫ %s", status))
	}
}

func (m *DetailPaneModel) formatAction(action string) string {
	actionMap := map[string]string{
		"update":   "⬆️  Update",
		"snapshot": "📸 Snapshot",
		"rollback": "↩️  Rollback",
		"start":    "▶️  Start",
		"stop":     "⏹️  Stop",
		"restart":  "🔄 Restart",
	}
	
	if formatted, ok := actionMap[strings.ToLower(action)]; ok {
		return LabelStyle.Render(formatted)
	}
	return LabelStyle.Render(action)
}