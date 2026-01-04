package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	ColorPrimary   = lipgloss.Color("#7D56F4")
	ColorSecondary = lipgloss.Color("#F25D94")
	ColorAccent    = lipgloss.Color("#00D9FF")
	ColorSuccess   = lipgloss.Color("#00FF00")
	ColorWarning   = lipgloss.Color("#FFA500")
	ColorError     = lipgloss.Color("#FF0000")
	ColorInfo      = lipgloss.Color("#00D9FF")
	ColorMuted     = lipgloss.Color("#626262")
	ColorText      = lipgloss.Color("#FAFAFA")
	ColorBg        = lipgloss.Color("#1a1a1a")
	ColorBgLight   = lipgloss.Color("#2a2a2a")
	ColorBgDark    = lipgloss.Color("#0a0a0a")
	ColorBorder    = lipgloss.Color("#3C3C3C")
)

// Styles
var (
	TitleStyle = lipgloss.NewStyle().
			Width(70).
			Foreground(ColorText).
			Background(ColorPrimary).
			Align(lipgloss.Left).
			MarginLeft(1).
			Padding(0, 1)

	HeaderStyle = lipgloss.NewStyle().
			Width(100)

	ContainerHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			Align(lipgloss.Center).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(ColorBorder)

	TabTitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorText).
		MarginTop(1).
		Padding(0, 0)
		
	TabContainerStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorAccent).
		MarginTop(1).
		Padding(0, 0)

	ContainerFooterStyle = lipgloss.NewStyle().
		Foreground(ColorMuted).
		Align(lipgloss.Center).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		BorderForeground(ColorBorder)

	DefaultContainerStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Strikethrough(true).
			Padding(0, 1)

	SelectedContainerStyle = lipgloss.NewStyle().
			// Foreground(ColorText).
			// Background(ColorSecondary).
			Foreground(ColorAccent).
			Bold(true).
			Faint(true).
			Padding(0, 1)

	ContainerPaneStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary)
	
	VerticalDividerStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			PaddingLeft(1).
			PaddingRight(1)

	ActiveTabStyle = lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(ColorSecondary).
			BorderForeground(ColorSecondary).
			Bold(true)

	InactiveTabStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Foreground(ColorText)

	FocusedPaneStyle = lipgloss.NewStyle()

	UnfocusedPaneStyle = lipgloss.NewStyle().
			Faint(true)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Padding(0, 1)

	ErrorFooterStyle = lipgloss.NewStyle().
				Foreground(ColorError).
				Padding(0, 1)

	// Pane styles
	BorderedBoxStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(ColorPrimary).
				Padding(0, 0)

	NoBorderBoxStyle = lipgloss.NewStyle().
				Padding(0, 0)

	LabelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSecondary)

	AccentLabelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorAccent)

	ValueStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	MutedValueStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	SectionTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorPrimary).
				MarginBottom(1)

	HelpStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			MarginTop(1).
			MarginLeft(2)

	EmptyStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Align(lipgloss.Center, lipgloss.Center)

	// Status styles
	StatusRunningStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorSuccess)

	StatusStoppedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorError)

	StatusPausedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorWarning)

	StatusRestartStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorAccent)

	StatusOtherStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorText)

	// Health styles
	HealthyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSuccess)

	UnhealthyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorError)

	HealthStartingStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorWarning)

	// Update available style
	UpdateAvailableStyle = lipgloss.NewStyle().
				Foreground(ColorWarning).
				Bold(true)

	// Badge styles
	BadgeStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Bold(true)

	BadgeSuccessStyle = BadgeStyle.Copy().
				Foreground(ColorText).
				Background(ColorSuccess)

	BadgeWarningStyle = BadgeStyle.Copy().
				Foreground(ColorBgDark).
				Background(ColorWarning)

	BadgeErrorStyle = BadgeStyle.Copy().
				Foreground(ColorText).
				Background(ColorError)

	BadgeInfoStyle = BadgeStyle.Copy().
			Foreground(ColorText).
			Background(ColorInfo)
)

// Helper functions

// Render a progress bar
func RenderProgressBar(value, max float64, width int) string {
	if max == 0 {
		return ""
	}

	filled := int((value / max) * float64(width))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	bar := lipgloss.NewStyle().Render(
		lipgloss.JoinHorizontal(
			lipgloss.Left,
			lipgloss.NewStyle().Foreground(getProgressColor(value, max)).Render(lipgloss.PlaceHorizontal(filled, lipgloss.Left, "█", lipgloss.WithWhitespaceChars("█"))),
			lipgloss.NewStyle().Foreground(ColorBorder).Render(lipgloss.PlaceHorizontal(width-filled, lipgloss.Left, "░", lipgloss.WithWhitespaceChars("░"))),
		),
	)

	return bar
}

// Progress color based on percentage
func getProgressColor(value, max float64) lipgloss.Color {
	percent := (value / max) * 100
	if percent < 50 {
		return ColorSuccess
	} else if percent < 80 {
		return ColorWarning
	}
	return ColorError
}

// Format bytes into readable format
func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	if exp >= len("KMGTPE") {
		exp = len("KMGTPE") - 1
	}
	
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// Truncate a string with ellipsis
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}