package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Custom type for multiple timestamp formats
type FlexTime struct {
	time.Time
}

// Custom JSON unmarshaling for time parsing
func (ft *FlexTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		ft.Time = time.Time{}
		return nil
	}

	// Try standard formats
	standardFormats := []string{
		time.RFC3339Nano, // 2006-01-02T15:04:05.999999999Z07:00
		time.RFC3339,     // 2006-01-02T15:04:05Z07:00
	}
	
	for _, format := range standardFormats {
		if t, err := time.Parse(format, s); err == nil {
			ft.Time = t
			return nil
		}
	}

	// Custom formats, multiple precisions
	customFormats := []string{
		"2006-01-02T15:04:05.999999999", 
		"2006-01-02T15:04:05.99999999",  
		"2006-01-02T15:04:05.9999999",   
		"2006-01-02T15:04:05.999999",    
		"2006-01-02T15:04:05.99999",     
		"2006-01-02T15:04:05.9999",      
		"2006-01-02T15:04:05.999",       
		"2006-01-02T15:04:05.99",        
		"2006-01-02T15:04:05.9",         
		"2006-01-02T15:04:05",           
	}
	
	for _, format := range customFormats {
		if t, err := time.Parse(format, s); err == nil {
			ft.Time = t
			return nil
		}
	}

	// Try with Z suffix
	for _, format := range customFormats {
		if t, err := time.Parse(format+"Z", s); err == nil {
			ft.Time = t
			return nil
		}
	}

	return fmt.Errorf("failed to parse time %q", s)
}

// Custom JSON marshaling
func (ft FlexTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(ft.Time)
}

// from /api/containers
type Container struct {
	Name    string   `json:"name"`
	Image   string   `json:"image"`
	Status  string   `json:"status"`
	Created FlexTime `json:"created"`
}

// from /api/containers/<name>
type ContainerDetails struct {
	Name          string                       `json:"name"`
	Image         string                       `json:"image"`
	ImageDigest   string                       `json:"image_digest"`
	ImageID       string                       `json:"image_id"`
	Status        string                       `json:"status"`
	EnvVars       []string                     `json:"env_vars"`
	Ports         map[string][]PortBinding     `json:"ports"`
	Networks      []string                     `json:"networks"`
	RestartPolicy RestartPolicy                `json:"restart_policy"`
	ComposeProject string                      `json:"compose_project"`
	CurrentTag    string                       `json:"current_tag"`
}

type PortBinding struct {
	HostIP   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}

type RestartPolicy struct {
	Name              string `json:"Name"`
	MaximumRetryCount int    `json:"MaximumRetryCount"`
}

// from /api/containers/<name>/stats
type ContainerStats struct {
	Container  string         `json:"container"`
	CPUPercent float64        `json:"cpu_percent"`
	Memory     MemoryStats    `json:"memory"`
	Network    NetworkStats   `json:"network"`
	BlockIO    BlockIOStats   `json:"block_io"`
	Timestamp  time.Time      `json:"timestamp"`
}

type MemoryStats struct {
	Usage    uint64  `json:"usage"`
	Limit    uint64  `json:"limit"`
	Percent  float64 `json:"percent"`
	UsageMB  float64 `json:"usage_mb"`
	LimitMB  float64 `json:"limit_mb"`
}

type NetworkStats struct {
	RxBytes uint64  `json:"rx_bytes"`
	TxBytes uint64  `json:"tx_bytes"`
	RxMB    float64 `json:"rx_mb"`
	TxMB    float64 `json:"tx_mb"`
}

type BlockIOStats struct {
	ReadBytes  uint64  `json:"read_bytes"`
	WriteBytes uint64  `json:"write_bytes"`
	ReadMB     float64 `json:"read_mb"`
	WriteMB    float64 `json:"write_mb"`
}

// Stats for all containers
type AllStats struct {
	Stats map[string]ContainerStats `json:"stats"`
}

// Container logs
type LogsResponse struct {
	Container string   `json:"container"`
	Logs      []string `json:"logs"`
	Tail      int      `json:"tail"`
}

// Container snapshot history
type HistoryResponse struct {
	Container string         `json:"container"`
	History   []HistoryEntry `json:"history"`
}

// Container history entry
type HistoryEntry struct {
	ID            int      `json:"id"`
	ContainerName string   `json:"container_name"`
	ImageVersion  string   `json:"image_version"`
	ImageDigest   string   `json:"image_digest"`
	Timestamp     FlexTime `json:"timestamp"`
	Action        string   `json:"action"`
}

// from /api/snapshots/<id>
type Snapshot struct {
	ID            int      `json:"id"`
	ContainerName string   `json:"container_name"`
	ImageVersion  string   `json:"image_version"`
	ImageDigest   string   `json:"image_digest"`
	Timestamp     FlexTime `json:"timestamp"`
	Action        string   `json:"action"`
}

// Update availability
type UpdateInfo struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	CurrentDigest  string `json:"current_digest,omitempty"`
	LatestDigest   string `json:"latest_digest,omitempty"`
}

// Auto-update config
type AutoUpdateConfig struct {
	Container              string    `json:"container"`
	Enabled                bool      `json:"enabled"`
	CheckIntervalHours     int       `json:"check_interval_hours"`
	HealthCheckDuration    int       `json:"health_check_duration"`
	AutoRollback           bool      `json:"auto_rollback"`
	CheckOnly              bool      `json:"check_only"`
	LastChecked            *FlexTime `json:"last_checked"`
	LastUpdated            *FlexTime `json:"last_updated"`
}

// Container health status
type HealthStatus struct {
	Container        string   `json:"container"`
	ContainerRunning bool     `json:"container_running"`
	DockerHealth     string   `json:"docker_health"`
	PortCheck        *bool    `json:"port_check"`
	OverallHealthy   bool     `json:"overall_healthy"`
	Timestamp        FlexTime `json:"timestamp"`
}

// Rollback request payload
type RollbackRequest struct {
	SnapshotID int `json:"snapshot_id"`
}

// Version tag change request
type VersionTagRequest struct {
	Tag string `json:"tag"`
}

// Auto-update config request
type AutoUpdateConfigRequest struct {
	Enabled                bool `json:"enabled"`
	CheckIntervalHours     int  `json:"check_interval_hours,omitempty"`
	HealthCheckDuration    int  `json:"health_check_duration,omitempty"`
	AutoRollback           bool `json:"auto_rollback,omitempty"`
	CheckOnly              bool `json:"check_only,omitempty"`
}

// API error response
type APIError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

// Generic operation result
type OperationResult struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}