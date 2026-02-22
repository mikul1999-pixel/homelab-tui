package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
	"github.com/mikul1999-pixel/homelab-tui/internal/config"
)

// Tab types
const (
	OverviewTab = iota
	ActionsTab
	LogsTab
	HistoryTab
	SettingsTab
)

// root Bubble Tea model
type Model struct {
	cfg           *config.Config
	client        *api.Client
	currentTab    int
    focusedOnList bool
	width         int
	height        int
	err           error
	statusMsg     string
	statusType    StatusType
	
	// Two-pane layout models
	containerList *CompactListModel
	overviewPane  *OverviewPaneModel
	actionsPane   *ActionsPaneModel
	logsPane      *LogsPaneModel
	historyPane   *HistoryPaneModel
	settingsPane  *SettingsPaneModel
	
	// State
	containers    []api.Container
	selectedIdx   int
	ready         bool
}

// NewModel creates a new root model
func NewModel(cfg *config.Config) *Model {
	client := api.NewClient(cfg.APIURL, cfg.APITimeout)
	
	return &Model{
		cfg:           cfg,
		client:        client,
		currentTab:    OverviewTab,
        focusedOnList: true,
		containerList: NewCompactListModel(),
		overviewPane:  NewOverviewPaneModel(),
		actionsPane:   NewActionsPaneModel(),
		logsPane:      NewLogsPaneModel(),
		historyPane:   NewHistoryPaneModel(),
		settingsPane:  NewSettingsPaneModel(),
	}
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.fetchContainers(),
		tea.EnterAltScreen,
	)
}

// Update handles messages
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		
		// Two-pane layout: left list + right content (tabs)
		listWidth := 25
		contentWidth := msg.Width - listWidth - 2
		contentHeight := msg.Height - 5 // Header + footer
		
		m.containerList.SetSize(listWidth, contentHeight)
		m.overviewPane.SetSize(contentWidth, contentHeight)
		m.actionsPane.SetSize(contentWidth, contentHeight)
		m.logsPane.SetSize(contentWidth, contentHeight)
		m.historyPane.SetSize(contentWidth, contentHeight)
		m.settingsPane.SetSize(contentWidth, contentHeight)

	case ContainersLoadedMsg:
		m.containers = msg.Containers
		m.containerList.SetContainers(msg.Containers)
		m.clearError()
		
		// Load data for first container if available
		if len(msg.Containers) > 0 {
			m.selectedIdx = 0
			cmds = append(cmds, m.loadDataForSelectedContainer())
		}

	case ContainerDetailsLoadedMsg:
		m.overviewPane.SetDetails(msg.Details)
		m.actionsPane.SetDetails(msg.Details)

	case ContainerStatsLoadedMsg:
		m.overviewPane.SetStats(msg.Stats)

	case LogsLoadedMsg:
		m.logsPane.SetLogs(msg.Response)

	case HistoryLoadedMsg:
		m.historyPane.SetHistory(msg.Response)

	case HealthLoadedMsg:
		m.overviewPane.SetHealth(msg.Health)

	case AutoUpdateConfigLoadedMsg:
		m.settingsPane.SetAutoUpdateConfig(msg.Config)

	case ActionCompleteMsg:
		m.setStatus(fmt.Sprintf("✓ %s: %s", msg.Action, msg.ContainerName), StatusSuccess)
		cmds = append(cmds, m.fetchContainers())
		if m.selectedContainer() != nil {
			cmds = append(cmds, m.loadDataForSelectedContainer())
		}

	case ErrorMsg:
		m.err = msg.Err

	case StatusMsg:
		m.setStatus(msg.Message, msg.Type)

	case ClearErrorMsg:
		m.clearError()

	case RefreshMsg:
		cmds = append(cmds, m.fetchContainers())
	}

	// Update container list (always active)
	var newList tea.Model
	newList, cmd = m.containerList.Update(msg)
	m.containerList = newList.(*CompactListModel)
	cmds = append(cmds, cmd)
	
	// Check if selection changed in list
	if m.containerList.SelectedIndex() != m.selectedIdx {
		m.selectedIdx = m.containerList.SelectedIndex()
		cmds = append(cmds, m.loadDataForSelectedContainer())
	}

	// Update current tab pane
    cmd = m.delegateToTab(msg)
    cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// View renders the UI
func (m *Model) View() string {
	if !m.ready {
		return "Loading..."
	}

	header := m.renderHeader()
	footer := m.renderFooter()

    // left/right focus indicator
    var focusLeft string
    if m.focusedOnList == true {
        focusLeft = AccentLabelStyle.Render(fmt.Sprintf("[h]"))
    } else {
        focusLeft = MutedValueStyle.Render(fmt.Sprintf(" h "))
    }
    var focusRight string
    if m.focusedOnList == false {
        focusRight = AccentLabelStyle.Render(fmt.Sprintf("[l]"))
    } else {
        focusRight = MutedValueStyle.Render(fmt.Sprintf(" l "))
    }
	gap := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Background(ColorBgDark).
		Render("|")
    focus := focusLeft + gap + focusRight
	
	// Two-pane layout
	leftList := m.containerList.View()
    leftPane := lipgloss.JoinVertical(
		lipgloss.Right,
		leftList,
		focus,
	)
	
	var rightPane string
	switch m.currentTab {
	case OverviewTab:
		rightPane = m.overviewPane.View()
	case ActionsTab:
		rightPane = m.actionsPane.View()
	case LogsTab:
		rightPane = m.logsPane.View()
	case HistoryTab:
		rightPane = m.historyPane.View()
	case SettingsTab:
		rightPane = m.settingsPane.View()
	}
	
	// Combine panes horizontally
    content := lipgloss.NewStyle().
        Width(m.width).
        Height(m.height - lipgloss.Height(header) - lipgloss.Height(footer)).
        Render(lipgloss.JoinHorizontal(
            lipgloss.Top,
            leftPane,
            rightPane,
        ))

    // Stack header & footer
    ui := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		content,
		footer,
	)

    return lipgloss.NewStyle().
        Width(m.width).
        Height(m.height).
        Padding(0).
        Align(lipgloss.Left, lipgloss.Top).
        Background(ColorBgDark).
        Render(ui)
}

// renderHeader renders the header with tabs
func (m *Model) renderHeader() string {
	versionNumber := "0.1.1"


    title := TitleStyle.
	    Render(fmt.Sprintf("Homelab Manager %s", versionNumber))
	
	// Tab names
	tabs := []string{"Overview", "Actions", "Logs", "History", "Settings"}
	var tabViews []string
	
	for i, tab := range tabs {
		if i == m.currentTab {
			tabViews = append(tabViews, ActiveTabStyle.Render(fmt.Sprintf("%s [%d]", tab, i+1)))
		} else {
			tabViews = append(tabViews, InactiveTabStyle.Render(fmt.Sprintf("%s [%d]", tab, i+1)))
		}
	}
	
	tabBar := lipgloss.JoinHorizontal(lipgloss.Left, tabViews...)
	titleBar := lipgloss.JoinHorizontal(lipgloss.Left, title, tabBar)
	
	headerStyle := HeaderStyle.Width(m.width)
	
	return headerStyle.Render(
		lipgloss.JoinVertical(
			lipgloss.Left,
			titleBar,
			" ",
		),
	)
}

// renderFooter renders the footer with help text or error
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
	
	keys := "q: quit • r: refresh • 1-5: tabs"
	return style.Render(keys)
}

// Helper methods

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

func (m *Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    switch msg.String() {
    case "ctrl+c", "q":
        return m, tea.Quit

    // Focus Left
    case "h":
        m.focusedOnList = true
        return m, nil

    // Focus Right
    case "l":
        m.focusedOnList = false
        return m, nil

    case "tab":
        m.currentTab = (m.currentTab + 1) % 5
        m.focusedOnList = false // Auto-focus right on tab
        return m, m.loadCurrentTabData()

    case "shift+tab":
        m.currentTab = (m.currentTab - 1 + 5) % 5
        m.focusedOnList = false
        return m, m.loadCurrentTabData()

    case "1", "2", "3", "4", "5":
        m.currentTab = int(msg.String()[0] - '1')
        m.focusedOnList = false
        return m, m.loadCurrentTabData()

    case "r":
        m.setStatus("Refreshing...", StatusInfo)
        return m, m.fetchContainers()
    
    default:
        // Delegate to tabs
        if m.focusedOnList {
            var newList tea.Model
            var cmd tea.Cmd
            newList, cmd = m.containerList.Update(msg)
            m.containerList = newList.(*CompactListModel)
            
            // Reload right-side data if list selection changed
            if m.containerList.SelectedIndex() != m.selectedIdx {
                m.selectedIdx = m.containerList.SelectedIndex()
                return m, tea.Batch(cmd, m.loadDataForSelectedContainer())
            }
            return m, cmd
        }

        return m, m.delegateToTab(msg)
    }
}

func (m *Model) delegateToTab(msg tea.Msg) tea.Cmd {
    var cmd tea.Cmd
    var newModel tea.Model

    switch m.currentTab {
    case OverviewTab:
        newModel, cmd = m.overviewPane.Update(msg)
        m.overviewPane = newModel.(*OverviewPaneModel)
    case ActionsTab:
        newModel, cmd = m.actionsPane.Update(msg)
        m.actionsPane = newModel.(*ActionsPaneModel)
    case LogsTab:
        newModel, cmd = m.logsPane.Update(msg)
        m.logsPane = newModel.(*LogsPaneModel)
    case HistoryTab:
        newModel, cmd = m.historyPane.Update(msg)
        m.historyPane = newModel.(*HistoryPaneModel)
    case SettingsTab:
        newModel, cmd = m.settingsPane.Update(msg)
        m.settingsPane = newModel.(*SettingsPaneModel)
    }
    return cmd
}

func (m *Model) loadDataForSelectedContainer() tea.Cmd {
	container := m.selectedContainer()
	if container == nil {
		return nil
	}
	
	var cmds []tea.Cmd
	
	// Always fetch details and stats for overview
	cmds = append(cmds, m.fetchContainerDetails(container.Name))
	cmds = append(cmds, m.fetchContainerStats(container.Name))
    cmds = append(cmds, m.fetchHealth(container.Name))
	
	// Load tab-specific data
	cmds = append(cmds, m.loadCurrentTabData())
	
	return tea.Batch(cmds...)
}

func (m *Model) loadCurrentTabData() tea.Cmd {
	container := m.selectedContainer()
	if container == nil {
		return nil
	}
	
	var cmds []tea.Cmd
	
	switch m.currentTab {
	case LogsTab:
		cmds = append(cmds, m.fetchLogs(container.Name, m.cfg.LogTailLines))
	case HistoryTab:
		cmds = append(cmds, m.fetchHistory(container.Name))
	case SettingsTab:
		cmds = append(cmds, m.fetchAutoUpdateConfig(container.Name))
	}
	
	return tea.Batch(cmds...)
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

func (m *Model) fetchHistory(name string) tea.Cmd {
	return func() tea.Msg {
		history, err := m.client.GetHistory(name)
		if err != nil {
			return ErrorMsg{err}
		}
		return HistoryLoadedMsg{Response: history}
	}
}

func (m *Model) fetchHealth(name string) tea.Cmd {
	return func() tea.Msg {
		health, err := m.client.CheckHealth(name)
		if err != nil {
			return ErrorMsg{err}
		}
		return HealthLoadedMsg{Health: health}
	}
}

func (m *Model) fetchAutoUpdateConfig(name string) tea.Cmd {
	return func() tea.Msg {
		config, err := m.client.GetAutoUpdateConfig(name)
		if err != nil {
			return ErrorMsg{err}
		}
		return AutoUpdateConfigLoadedMsg{Config: config}
	}
}