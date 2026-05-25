package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultLoggerURL = "http://logger.default.svc.cluster.local:8080/log"
	requestTimeout   = 5 * time.Second
)

type Client struct {
	url        string
	httpClient *http.Client
}

type LogEntry struct {
	Timestamp  string            `json:"timestamp"`
	Direction  string            `json:"direction"` // "request" or "response"
	Method     string            `json:"method"`
	Parameters map[string]string `json:"parameters"`
	Error      string            `json:"error,omitempty"`
	Latency    string            `json:"latency,omitempty"`
}

func NewClient(url string) *Client {
	if url == "" {
		url = defaultLoggerURL
	}
	return &Client{
		url: url,
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

func (c *Client) LogRequest(method string, params map[string]string) {
	entry := LogEntry{
		Timestamp:  time.Now().Format(time.RFC3339),
		Direction:  "request",
		Method:     method,
		Parameters: params,
	}
	c.send(entry)
}

func (c *Client) LogResponse(method string, params map[string]string, err error, latency time.Duration) {
	entry := LogEntry{
		Timestamp:  time.Now().Format(time.RFC3339),
		Direction:  "response",
		Method:     method,
		Parameters: params,
		Latency:    latency.String(),
	}
	if err != nil {
		entry.Error = err.Error()
	}
	c.send(entry)
}

func (c *Client) send(entry LogEntry) {
	payload, err := json.Marshal(entry)
	if err != nil {
		fmt.Printf("WARNING: Failed to marshal log entry: %v\n", err)
		return
	}

	req, err := http.NewRequest(http.MethodPost, c.url, bytes.NewBuffer(payload))
	if err != nil {
		fmt.Printf("WARNING: Failed to create HTTP request: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		fmt.Printf("WARNING: Failed to send log to %s: %v\n", c.url, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("WARNING: Logger returned status %d: %s\n", resp.StatusCode, string(body))
	}
}
