package ui

import (
    "fmt"

    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
    "github.com/mikul1999-pixel/homelab-tui/internal/api"
    "github.com/mikul1999-pixel/homelab-tui/internal/config"
)

// View types
const (
    ContainerListView = iota
    DetailView
    LogsView
    SnapshotsView
)

// Root Bubble Tea model
type Model struct {
    cfg         *config.Config
    client      *api.Client
    currentView int
    width       int
    height      int
    err         error
    statusMsg   string
    statusType  StatusType

    // Submodels
    containerList *ContainerListModel
    detailPane    *DetailPaneModel
    logsPane      *LogsPaneModel
    snapshotPane  *SnapshotPaneModel

    // State
    containers  []api.Container
    selectedIdx int
    ready       bool
}

// Create a new root model
func NewModel(cfg *config.Config) *Model {
    client := api.NewClient(cfg.APIURL, cfg.APITimeout)

    return &Model{
        cfg:           cfg,
        client:        client,
        currentView:   ContainerListView,
        containerList: NewContainerListModel(),
        detailPane:    NewDetailPaneModel(),
        logsPane:      NewLogsPaneModel(),
        snapshotPane:  NewSnapshotPaneModel(),
    }
}

// Init the model
func (m *Model) Init() tea.Cmd {
    return tea.Batch(
        m.fetchContainers(),
        tea.EnterAltScreen,
    )
}

// Handle messages
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    // Global + system messages
    switch msg := msg.(type) {
	case tea.KeyMsg:
		handled, cmd := m.handleGlobalKey(msg)
		if handled {
			return m, cmd
		}


    case tea.WindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
        m.ready = true

        // Update submodels with new size
        height := msg.Height - 8
        m.containerList.SetSize(msg.Width, height)
        m.detailPane.SetSize(msg.Width, height)
        m.logsPane.SetSize(msg.Width, height)
        m.snapshotPane.SetSize(msg.Width, height)

    case ContainersLoadedMsg:
        m.containers = msg.Containers
        m.containerList.SetContainers(msg.Containers)
        m.clearError()

        // Load details for first container if available
        if len(msg.Containers) > 0 {
            m.selectedIdx = 0
            cmds = append(cmds, m.fetchContainerDetails(msg.Containers[0].Name))
        }

    case ContainerDetailsLoadedMsg:
        m.detailPane.SetDetails(msg.Details)
        // Fetch stats and history
        if msg.Details != nil {
            cmds = append(cmds, m.fetchContainerStats(msg.Details.Name))
            cmds = append(cmds, m.fetchHistory(msg.Details.Name))
        }

    case ContainerStatsLoadedMsg:
        m.detailPane.SetStats(msg.Stats)

    case LogsLoadedMsg:
        m.logsPane.SetLogs(msg.Response)

    case SnapshotsLoadedMsg:
        m.snapshotPane.SetSnapshots(msg.Snapshots)

    case HistoryLoadedMsg:
        m.detailPane.SetHistory(msg.Response)

    case ActionCompleteMsg:
        m.setStatus(fmt.Sprintf("✓ %s: %s", msg.Action, msg.ContainerName), StatusSuccess)
        // Refresh containers and details
        cmds = append(cmds, m.fetchContainers())
        if c := m.selectedContainer(); c != nil {
            cmds = append(cmds, m.fetchContainerDetails(c.Name))
        }

    case ErrorMsg:
        m.err = msg.Err

    case StatusMsg:
        m.setStatus(msg.Message, msg.Type)

    case ClearErrorMsg:
        m.clearError()

    case RefreshMsg:
        cmds = append(cmds, m.fetchContainers())

    case SelectContainerMsg:
        // Find and select container by name
        for i, c := range m.containers {
            if c.Name == msg.Name {
                m.selectedIdx = i
                cmds = append(cmds, m.fetchContainerDetails(c.Name))
                break
            }
        }
    }

    // Forward to current submodel
    cmds = append(cmds, m.updateActiveSubmodel(msg)...)

    return m, tea.Batch(cmds...)
}

// Render the UI
func (m *Model) View() string {
    if !m.ready {
        return "Loading..."
    }

    header := m.renderHeader()
    footer := m.renderFooter()

    // Active content
    var content string
    switch m.currentView {
    case ContainerListView:
        content = m.containerList.View()
    case DetailView:
        content = m.detailPane.View()
    case LogsView:
        content = m.logsPane.View()
    case SnapshotsView:
        content = m.snapshotPane.View()
    }

    return lipgloss.JoinVertical(
        lipgloss.Left,
        header,
        content,
        footer,
    )
}

// Render the header with title and tabs
func (m *Model) renderHeader() string {
    title := TitleStyle.Render("🐳 Homelab Docker Manager")

    tabs := []string{"Containers", "Details", "Logs", "Snapshots"}
    var tabViews []string

    for i, tab := range tabs {
        if i == m.currentView {
            tabViews = append(tabViews, ActiveTabStyle.Render(fmt.Sprintf("%d. %s", i+1, tab)))
        } else {
            tabViews = append(tabViews, InactiveTabStyle.Render(fmt.Sprintf("%d. %s", i+1, tab)))
        }
    }

    tabBar := lipgloss.JoinHorizontal(lipgloss.Left, tabViews...)
    headerStyle := HeaderStyle.Copy().Width(m.width)

    return headerStyle.Render(
        lipgloss.JoinVertical(
            lipgloss.Left,
            title,
            tabBar,
        ),
    )
}

// Render the footer with help text or error
func (m *Model) renderFooter() string {
    style := FooterStyle.Copy().Width(m.width)

    if m.err != nil {
        return ErrorFooterStyle.Copy().Width(m.width).Render(fmt.Sprintf("Error: %v", m.err))
    }

    if m.statusMsg != "" {
        var statusStyle lipgloss.Style
        switch m.statusType {
        case StatusSuccess:
            statusStyle = style.Copy().Foreground(ColorSuccess)
        case StatusWarning:
            statusStyle = style.Copy().Foreground(ColorWarning)
        case StatusError:
            statusStyle = style.Copy().Foreground(ColorError)
        default:
            statusStyle = style.Copy().Foreground(ColorInfo)
        }
        return statusStyle.Render(m.statusMsg)
    }

    keys := "q: quit • r: refresh • tab/1-4: switch view • ↑/↓: navigate"
    return style.Render(keys)
}

// ---- Helpers ----

func (m *Model) selectedContainer() *api.Container {
    if m.selectedIdx >= 0 && m.selectedIdx < len(m.containers) {
        return &m.containers[m.selectedIdx]
    }
    return nil
}

func (m *Model) setStatus(msg string, statusType StatusType) {
    m.statusMsg = msg
    m.statusType = statusType
    m.err = nil
}

func (m *Model) clearError() {
    m.err = nil
    m.statusMsg = ""
}

// Global key handling (view switching, actions, quit)
// If handled == false, forward the key to submodels.
func (m *Model) handleGlobalKey(msg tea.KeyMsg) (bool, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg.String() {

    // Quit
    case "ctrl+c", "q":
        return true, tea.Quit

    // Cycle views
    case "tab":
        m.currentView = (m.currentView + 1) % 4
        cmds = append(cmds, m.loadCurrentViewData())
        return true, tea.Batch(cmds...)

    // Tab switching
    case "1":
        m.currentView = ContainerListView
        return true, nil
    case "2":
        m.currentView = DetailView
        return true, m.loadCurrentViewData()
    case "3":
        m.currentView = LogsView
        return true, m.loadCurrentViewData()
    case "4":
        m.currentView = SnapshotsView
        return true, m.fetchSnapshots()

    // Refresh
    case "r":
        cmds = append(cmds, m.fetchContainers())
        m.setStatus("Refreshing...", StatusInfo)
        return true, tea.Batch(cmds...)

    // Container actions
    case "s", "x", "t", "u", "c":
        container := m.selectedContainer()
        if container == nil {
            return true, nil
        }

        switch msg.String() {
        case "s":
            cmds = append(cmds, m.startContainer(container.Name))
            m.setStatus(fmt.Sprintf("Starting %s...", container.Name), StatusInfo)
        case "x":
            cmds = append(cmds, m.stopContainer(container.Name))
            m.setStatus(fmt.Sprintf("Stopping %s...", container.Name), StatusInfo)
        case "t":
            cmds = append(cmds, m.restartContainer(container.Name))
            m.setStatus(fmt.Sprintf("Restarting %s...", container.Name), StatusInfo)
        case "u":
            cmds = append(cmds, m.updateContainer(container.Name))
            m.setStatus(fmt.Sprintf("Updating %s...", container.Name), StatusInfo)
        case "c":
            cmds = append(cmds, m.createSnapshot(container.Name))
            m.setStatus(fmt.Sprintf("Creating snapshot of %s...", container.Name), StatusInfo)
        }

        return true, tea.Batch(cmds...)
    }

    // Not handled --> let submodels receive it
    return false, nil
}


// Load data needed for the current view
func (m *Model) loadCurrentViewData() tea.Cmd {
    var cmds []tea.Cmd

    container := m.selectedContainer()
    if container == nil {
        return nil
    }

    switch m.currentView {
    case DetailView:
        cmds = append(cmds, m.fetchContainerDetails(container.Name))
    case LogsView:
        cmds = append(cmds, m.fetchLogs(container.Name, m.cfg.LogTailLines))
    }

    return tea.Batch(cmds...)
}

// Update the active submodel and collect cmds
func (m *Model) updateActiveSubmodel(msg tea.Msg) []tea.Cmd {
    var cmds []tea.Cmd
    var cmd tea.Cmd

    switch m.currentView {
    case ContainerListView:
        var newList tea.Model
        newList, cmd = m.containerList.Update(msg)
        m.containerList = newList.(*ContainerListModel)
        cmds = append(cmds, cmd)

        // Check if selection changed
        if m.containerList.SelectedIndex() != m.selectedIdx && m.containerList.SelectedIndex() >= 0 {
            m.selectedIdx = m.containerList.SelectedIndex()
            if m.selectedIdx < len(m.containers) {
                cmds = append(cmds, m.fetchContainerDetails(m.containers[m.selectedIdx].Name))
            }
        }

    case DetailView:
        var newDetail tea.Model
        newDetail, cmd = m.detailPane.Update(msg)
        m.detailPane = newDetail.(*DetailPaneModel)
        cmds = append(cmds, cmd)

    case LogsView:
        var newLogs tea.Model
        newLogs, cmd = m.logsPane.Update(msg)
        m.logsPane = newLogs.(*LogsPaneModel)
        cmds = append(cmds, cmd)

    case SnapshotsView:
        var newSnaps tea.Model
        newSnaps, cmd = m.snapshotPane.Update(msg)
        m.snapshotPane = newSnaps.(*SnapshotPaneModel)
        cmds = append(cmds, cmd)
    }

    return cmds
}


// API command wrappers

func (m *Model) fetchContainers() tea.Cmd {
	return func() tea.Msg {
		containers, err := m.client.ListContainers()
		if err != nil {
			return ErrorMsg{err}
		}
		return ContainersLoadedMsg{Containers: containers}
	}
}

func (m *Model) fetchContainerDetails(name string) tea.Cmd {
	return func() tea.Msg {
		details, err := m.client.GetContainer(name)
		if err != nil {
			return ErrorMsg{err}
		}
		return ContainerDetailsLoadedMsg{Details: details}
	}
}

func (m *Model) fetchContainerStats(name string) tea.Cmd {
	return func() tea.Msg {
		stats, err := m.client.GetContainerStats(name)
		if err != nil {
			return ErrorMsg{err}
		}
		return ContainerStatsLoadedMsg{Name: name, Stats: stats}
	}
}

func (m *Model) fetchLogs(name string, tail int) tea.Cmd {
	return func() tea.Msg {
		logs, err := m.client.GetLogs(name, tail)
		if err != nil {
			return ErrorMsg{err}
		}
		return LogsLoadedMsg{Response: logs}
	}
}

func (m *Model) fetchSnapshots() tea.Cmd {
	return func() tea.Msg {
		snapshots, err := m.client.ListSnapshots()
		if err != nil {
			return ErrorMsg{err}
		}
		return SnapshotsLoadedMsg{Snapshots: snapshots}
	}
}

func (m *Model) fetchHistory(name string) tea.Cmd {
	return func() tea.Msg {
		history, err := m.client.GetHistory(name)
		if err != nil {
			return ErrorMsg{err}
		}
		return HistoryLoadedMsg{Response: history}
	}
}

func (m *Model) startContainer(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.StartContainer(name); err != nil {
			return ErrorMsg{err}
		}
		return ActionCompleteMsg{Action: "Started", ContainerName: name}
	}
}

func (m *Model) stopContainer(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.StopContainer(name); err != nil {
			return ErrorMsg{err}
		}
		return ActionCompleteMsg{Action: "Stopped", ContainerName: name}
	}
}

func (m *Model) restartContainer(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.RestartContainer(name); err != nil {
			return ErrorMsg{err}
		}
		return ActionCompleteMsg{Action: "Restarted", ContainerName: name}
	}
}

func (m *Model) updateContainer(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.UpdateContainer(name); err != nil {
			return ErrorMsg{err}
		}
		return ActionCompleteMsg{Action: "Updated", ContainerName: name}
	}
}

func (m *Model) createSnapshot(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.CreateSnapshot(name); err != nil {
			return ErrorMsg{err}
		}
		return ActionCompleteMsg{Action: "Snapshot created", ContainerName: name}
	}
}