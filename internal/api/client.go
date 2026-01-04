package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"net/http"
	"time"
)

// API client homelab-manager
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// Create a new API client
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// ---- helpers ----

func ExtractRepo(s string) string {
    // strip digest if present
    if i := strings.Index(s, "@"); i != -1 {
        s = s[:i]
    }

    // strip tag if present
    if i := strings.Index(s, ":"); i != -1 {
        s = s[:i]
    }

    return s
}

func ExtractTag(s string) string {
    if i := strings.Index(s, ":"); i != -1 {
        s = s[i+1:]
    }

    return s
}

func ExtractDigest(s string) string {
    if i := strings.Index(s, "@"); i != -1 {
        s = s[i+1:]
    }

    return s
}

func ExtractTagOrDigest(s string) string {
    // extract digest if present
    if i := strings.Index(s, "@"); i != -1 {
        s = s[i+1:]
    }

    // extract tag if present
    if i := strings.Index(s, ":"); i != -1 {
        s = s[i+1:]
    }

    return s
}

// ---- API pulls ----

// HTTP request and handle errors
func (c *Client) doRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := c.baseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// Decode a JSON response
func (c *Client) decodeResponse(resp *http.Response, target interface{}) error {
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr APIError
		if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
			bodyBytes, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
		}
		return fmt.Errorf("API error: %s", apiErr.Error)
	}

	if target != nil {
		if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// List of all containers
func (c *Client) ListContainers() ([]Container, error) {
	resp, err := c.doRequest("GET", "/containers", nil)
	if err != nil {
		return nil, err
	}

	var containers []Container
	if err := c.decodeResponse(resp, &containers); err != nil {
		return nil, err
	}

	return containers, nil
}

// Details for a specific container
func (c *Client) GetContainer(name string) (*ContainerDetails, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/containers/%s", name), nil)
	if err != nil {
		return nil, err
	}

	var details ContainerDetails
	if err := c.decodeResponse(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// Parse out http port
func (c *ContainerDetails) GetIPv4HostPort() string {
    for _, bindings := range c.Ports {
        for _, b := range bindings {
            if b.HostIP != "::" { // ignore IPv6
                return b.HostPort
            }
        }
    }
    return ""
}

// Resource usage stats for a container
func (c *Client) GetContainerStats(name string) (*ContainerStats, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/containers/%s/stats", name), nil)
	if err != nil {
		return nil, err
	}

	var stats ContainerStats
	if err := c.decodeResponse(resp, &stats); err != nil {
		return nil, err
	}

	return &stats, nil
}

// Stats for all containers
func (c *Client) GetAllStats() (*AllStats, error) {
	resp, err := c.doRequest("GET", "/containers/stats/all", nil)
	if err != nil {
		return nil, err
	}

	var stats AllStats
	if err := c.decodeResponse(resp, &stats); err != nil {
		return nil, err
	}

	return &stats, nil
}

// Start a container
func (c *Client) StartContainer(name string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/containers/%s/start", name), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to start container (status %d)", resp.StatusCode)
	}

	return nil
}

// Stop a container
func (c *Client) StopContainer(name string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/containers/%s/stop", name), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to stop container (status %d)", resp.StatusCode)
	}

	return nil
}

// Restart a container
func (c *Client) RestartContainer(name string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/containers/%s/restart", name), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to restart container (status %d)", resp.StatusCode)
	}

	return nil
}

// Logs for a container
func (c *Client) GetLogs(name string, tail int) (*LogsResponse, error) {
	path := fmt.Sprintf("/containers/%s/logs?tail=%d", name, tail)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var logsResp LogsResponse
	if err := c.decodeResponse(resp, &logsResp); err != nil {
		return nil, err
	}

	return &logsResp, nil
}

// Create a snapshot of a container
func (c *Client) CreateSnapshot(name string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/containers/%s/snapshot", name), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to create snapshot (status %d)", resp.StatusCode)
	}

	return nil
}

// Snapshot history of a container
func (c *Client) GetHistory(name string) (*HistoryResponse, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/containers/%s/history", name), nil)
	if err != nil {
		return nil, err
	}

	var historyResp HistoryResponse
	if err := c.decodeResponse(resp, &historyResp); err != nil {
		return nil, err
	}

	return &historyResp, nil
}

// Rollback a container to a specific snapshot
func (c *Client) Rollback(name string, snapshotID int) error {
	reqBody := RollbackRequest{SnapshotID: snapshotID}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.doRequest("POST", fmt.Sprintf("/containers/%s/rollback", name), bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to rollback (status %d)", resp.StatusCode)
	}

	return nil
}

// Change the major version tag of a container
func (c *Client) ChangeVersionTag(name, tag string) error {
	reqBody := VersionTagRequest{Tag: tag}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.doRequest("POST", fmt.Sprintf("/containers/%s/version-tag", name), bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to change version tag (status %d)", resp.StatusCode)
	}

	return nil
}

// Check the health of a container
func (c *Client) CheckHealth(name string) (*HealthStatus, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/containers/%s/health", name), nil)
	if err != nil {
		return nil, err
	}

	var health HealthStatus
	if err := c.decodeResponse(resp, &health); err != nil {
		return nil, err
	}

	return &health, nil
}

// Check if an update is available for a container
func (c *Client) CheckUpdate(name string) (*UpdateInfo, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/updates/%s/check", name), nil)
	if err != nil {
		return nil, err
	}

	var updateInfo UpdateInfo
	if err := c.decodeResponse(resp, &updateInfo); err != nil {
		return nil, err
	}

	return &updateInfo, nil
}

// Perform an update on a container
func (c *Client) UpdateContainer(name string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/updates/%s/update", name), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to update container (status %d)", resp.StatusCode)
	}

	return nil
}

// Get auto-update config for a container
func (c *Client) GetAutoUpdateConfig(name string) (*AutoUpdateConfig, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/updates/%s/auto-update", name), nil)
	if err != nil {
		return nil, err
	}

	var config AutoUpdateConfig
	if err := c.decodeResponse(resp, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// Configure auto-update for a container
func (c *Client) ConfigureAutoUpdate(name string, config AutoUpdateConfigRequest) error {
	jsonData, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.doRequest("POST", fmt.Sprintf("/updates/%s/auto-update", name), bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to configure auto-update (status %d)", resp.StatusCode)
	}

	return nil
}

// List of all snapshots
func (c *Client) ListSnapshots() ([]Snapshot, error) {
	resp, err := c.doRequest("GET", "/snapshots", nil)
	if err != nil {
		return nil, err
	}

	var snapshots []Snapshot
	if err := c.decodeResponse(resp, &snapshots); err != nil {
		return nil, err
	}

	return snapshots, nil
}

// Details for a specific snapshot
func (c *Client) GetSnapshot(id int) (*Snapshot, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/snapshots/%d", id), nil)
	if err != nil {
		return nil, err
	}

	var snapshot Snapshot
	if err := c.decodeResponse(resp, &snapshot); err != nil {
		return nil, err
	}

	return &snapshot, nil
}

// Delete a snapshot
func (c *Client) DeleteSnapshot(id int) error {
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/snapshots/%d", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to delete snapshot (status %d)", resp.StatusCode)
	}

	return nil
}