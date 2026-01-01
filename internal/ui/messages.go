package ui

import (
	"github.com/mikul1999-pixel/homelab-tui/internal/api"
)

// Bubble Tea messages for UI events

type ContainersLoadedMsg struct {
	Containers []api.Container
}

type ContainerDetailsLoadedMsg struct {
	Details *api.ContainerDetails
}

type ContainerStatsLoadedMsg struct {
	Name  string
	Stats *api.ContainerStats
}

type AllStatsLoadedMsg struct {
	Stats *api.AllStats
}

type LogsLoadedMsg struct {
	Response *api.LogsResponse
}

type SnapshotsLoadedMsg struct {
	Snapshots []api.Snapshot
}

type HistoryLoadedMsg struct {
	Response *api.HistoryResponse
}

type HealthLoadedMsg struct {
	Health *api.HealthStatus
}

type UpdateInfoLoadedMsg struct {
	Name       string
	UpdateInfo *api.UpdateInfo
}

type AutoUpdateConfigLoadedMsg struct {
	Config *api.AutoUpdateConfig
}

type ActionCompleteMsg struct {
	Action        string
	ContainerName string
	Message       string
}

type ErrorMsg struct {
	Err error
}

type StatusMsg struct {
	Message string
	Type    StatusType
}

type StatusType int

const (
	StatusInfo StatusType = iota
	StatusSuccess
	StatusWarning
	StatusError
)

type ClearErrorMsg struct{}

type RefreshMsg struct{}

type SelectContainerMsg struct {
	Name string
}

type TickMsg struct{}