package logger

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLogRequest(t *testing.T) {
	// Create test HTTP server
	var receivedEntry *LogEntry
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedEntry = &LogEntry{}
		json.Unmarshal(body, receivedEntry)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Create logger client
	client := NewClient(server.URL)

	// Log a request
	params := map[string]string{
		"volume_name": "test-vol",
		"capacity":    "1073741824",
	}
	client.LogRequest("CreateVolume", params)

	// Give it a moment to send
	time.Sleep(100 * time.Millisecond)

	// Verify
	if receivedEntry == nil {
		t.Fatal("No log entry received")
	}
	if receivedEntry.Direction != "request" {
		t.Errorf("Expected direction 'request', got '%s'", receivedEntry.Direction)
	}
	if receivedEntry.Method != "CreateVolume" {
		t.Errorf("Expected method 'CreateVolume', got '%s'", receivedEntry.Method)
	}
	if receivedEntry.Parameters["volume_name"] != "test-vol" {
		t.Errorf("Expected volume_name 'test-vol', got '%s'", receivedEntry.Parameters["volume_name"])
	}
}

func TestLogResponse(t *testing.T) {
	var receivedEntry *LogEntry
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedEntry = &LogEntry{}
		json.Unmarshal(body, receivedEntry)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	params := map[string]string{
		"volume_id": "vol-12345",
	}
	client.LogResponse("CreateVolume", params, nil, 150*time.Millisecond)

	time.Sleep(100 * time.Millisecond)

	if receivedEntry == nil {
		t.Fatal("No log entry received")
	}
	if receivedEntry.Direction != "response" {
		t.Errorf("Expected direction 'response', got '%s'", receivedEntry.Direction)
	}
	if receivedEntry.Latency == "" {
		t.Error("Expected latency to be set")
	}
	if receivedEntry.Error != "" {
		t.Errorf("Expected no error, got '%s'", receivedEntry.Error)
	}
}

func TestLogResponseWithError(t *testing.T) {
	var receivedEntry *LogEntry
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedEntry = &LogEntry{}
		json.Unmarshal(body, receivedEntry)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	params := map[string]string{}
	testErr := &testError{msg: "quota exceeded"}
	client.LogResponse("CreateVolume", params, testErr, 5*time.Millisecond)

	time.Sleep(100 * time.Millisecond)

	if receivedEntry == nil {
		t.Fatal("No log entry received")
	}
	if receivedEntry.Error != "quota exceeded" {
		t.Errorf("Expected error 'quota exceeded', got '%s'", receivedEntry.Error)
	}
}

func TestLoggerGracefulFailure(t *testing.T) {
	// Server that always returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	// Should not panic
	client.LogRequest("CreateVolume", map[string]string{})
	client.LogResponse("CreateVolume", map[string]string{}, nil, 0)
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
