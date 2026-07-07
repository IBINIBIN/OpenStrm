package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func setupIntegrationServer(t *testing.T) (*httptest.Server, func()) {
	t.Helper()

	eng, err := engine.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}

	srv := NewServer(eng, ":0")
	ts := httptest.NewServer(srv.Handler())

	cleanup := func() {
		ts.Close()
		eng.Close()
	}
	return ts, cleanup
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

func putJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(b))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT %s: %v", url, err)
	}
	return resp
}

func doReq(t *testing.T, method, url string, body io.Reader) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	return resp
}

func decodeResp(t *testing.T, resp *http.Response) Response {
	t.Helper()
	defer resp.Body.Close()
	var r Response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return r
}

// --- Full Lifecycle Test ---

func TestServer_FullLifecycle(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	// Step 1: Create a task.
	createBody := map[string]any{
		"name":        "lifecycle-test",
		"source_path": "/media/movies",
		"output_path": "/output/movies",
	}
	resp := postJSON(t, ts.URL+"/api/tasks", createBody)
	r := decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create: HTTP %d, code=%d, message=%s", resp.StatusCode, r.Code, r.Message)
	}
	if r.Code != ErrCodeOK {
		t.Fatalf("create: code=%d", r.Code)
	}

	// Extract created task ID.
	data, ok := r.Data.(map[string]any)
	if !ok {
		t.Fatalf("create: data is not a map, got %T", r.Data)
	}
	taskID := int64(data["id"].(float64))

	// Step 2: Get the created task.
	resp = doReq(t, http.MethodGet, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID), nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: HTTP %d", resp.StatusCode)
	}
	data, ok = r.Data.(map[string]any)
	if !ok {
		t.Fatalf("get: data is not a map")
	}
	if data["name"] != "lifecycle-test" {
		t.Errorf("get: name=%q, want lifecycle-test", data["name"])
	}

	// Step 3: List tasks.
	resp = doReq(t, http.MethodGet, ts.URL+"/api/tasks", nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: HTTP %d", resp.StatusCode)
	}
	tasks, ok := r.Data.([]any)
	if !ok {
		t.Fatalf("list: data is not a list, got %T", r.Data)
	}
	if len(tasks) != 1 {
		t.Fatalf("list: got %d tasks, want 1", len(tasks))
	}

	// Step 4: Update the task (partial update).
	updateBody := map[string]any{
		"name":    "updated-task",
		"enabled": false,
	}
	resp = putJSON(t, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID), updateBody)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update: HTTP %d, code=%d, message=%s", resp.StatusCode, r.Code, r.Message)
	}
	data, ok = r.Data.(map[string]any)
	if !ok {
		t.Fatalf("update: data is not a map")
	}
	if data["name"] != "updated-task" {
		t.Errorf("update: name=%q, want updated-task", data["name"])
	}
	if data["enabled"] != false {
		t.Errorf("update: enabled=%v, want false", data["enabled"])
	}

	// Step 5: Delete the task.
	resp = doReq(t, http.MethodDelete, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID), nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete: HTTP %d", resp.StatusCode)
	}

	// Step 6: Verify deletion (should 404).
	resp = doReq(t, http.MethodGet, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID), nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("get after delete: HTTP %d, want 404", resp.StatusCode)
	}
	if r.Code != ErrCodeNotFound {
		t.Errorf("get after delete: code=%d, want %d", r.Code, ErrCodeNotFound)
	}
}

func TestServer_RunTask(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	tmpDir := t.TempDir()
	createBody := map[string]any{
		"name":        "run-task",
		"source_path": tmpDir,
		"output_path": tmpDir,
		"enabled":     true,
	}
	resp := postJSON(t, ts.URL+"/api/tasks", createBody)
	r := decodeResp(t, resp)
	data := r.Data.(map[string]any)
	taskID := int64(data["id"].(float64))

	// Run the task.
	resp = doReq(t, http.MethodPost, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID)+"/run", nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("run: HTTP %d, code=%d, message=%s", resp.StatusCode, r.Code, r.Message)
	}

	// Retrieve logs.
	resp = doReq(t, http.MethodGet, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID)+"/logs", nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get logs: HTTP %d, code=%d, message=%s", resp.StatusCode, r.Code, r.Message)
	}
	logs, ok := r.Data.([]any)
	if !ok {
		t.Fatalf("get logs: data is not a list")
	}
	if len(logs) == 0 {
		t.Error("get logs: expected at least 1 log entry")
	}
}

func TestServer_RunDisabledTask(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	createBody := map[string]any{
		"name":        "disabled-task",
		"source_path": "/src",
		"output_path": "/out",
		"enabled":     false,
	}
	resp := postJSON(t, ts.URL+"/api/tasks", createBody)
	r := decodeResp(t, resp)
	data := r.Data.(map[string]any)
	taskID := int64(data["id"].(float64))

	resp = doReq(t, http.MethodPost, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID)+"/run", nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("run disabled: HTTP %d, want 400", resp.StatusCode)
	}
	if r.Code != ErrCodeDisabled {
		t.Errorf("run disabled: code=%d, want %d", r.Code, ErrCodeDisabled)
	}
}

func TestServer_Validation(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	tests := []struct {
		name string
		body map[string]any
	}{
		{"empty name", map[string]any{"source_path": "/src", "output_path": "/out"}},
		{"missing source_path", map[string]any{"name": "t"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := postJSON(t, ts.URL+"/api/tasks", tt.body)
			r := decodeResp(t, resp)

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("HTTP %d, want 400", resp.StatusCode)
			}
			if r.Code != ErrCodeValidation {
				t.Errorf("code=%d, want %d", r.Code, ErrCodeValidation)
			}
		})
	}
}

// --- 404 Tests ---

func TestServer_GetTask_NotFound(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	resp := doReq(t, http.MethodGet, ts.URL+"/api/tasks/9999", nil)
	r := decodeResp(t, resp)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("HTTP %d, want 404", resp.StatusCode)
	}
	if r.Code != ErrCodeNotFound {
		t.Errorf("code=%d, want %d", r.Code, ErrCodeNotFound)
	}
}

func TestServer_UpdateTask_NotFound(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	body := map[string]any{"name": "nope"}
	resp := putJSON(t, ts.URL+"/api/tasks/9999", body)
	r := decodeResp(t, resp)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("HTTP %d, want 404", resp.StatusCode)
	}
	if r.Code != ErrCodeNotFound {
		t.Errorf("code=%d, want %d", r.Code, ErrCodeNotFound)
	}
}

func TestServer_RunTask_NotFound(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	resp := doReq(t, http.MethodPost, ts.URL+"/api/tasks/9999/run", nil)
	r := decodeResp(t, resp)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("HTTP %d, want 404", resp.StatusCode)
	}
	if r.Code != ErrCodeNotFound {
		t.Errorf("code=%d, want %d", r.Code, ErrCodeNotFound)
	}
}

func TestServer_GetLogs_DefaultEmpty(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	// Create task but don't run it -- logs should be empty array.
	body := map[string]any{
		"name":        "no-logs",
		"source_path": "/src",
		"output_path": "/out",
	}
	resp := postJSON(t, ts.URL+"/api/tasks", body)
	r := decodeResp(t, resp)
	data := r.Data.(map[string]any)
	taskID := int64(data["id"].(float64))

	resp = doReq(t, http.MethodGet, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID)+"/logs", nil)
	r = decodeResp(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("HTTP %d, want 200", resp.StatusCode)
	}
	logs, ok := r.Data.([]any)
	if !ok {
		t.Fatalf("data is not a list, got %T", r.Data)
	}
	if len(logs) != 0 {
		t.Errorf("got %d logs, want 0", len(logs))
	}
}

func TestServer_InvalidTaskID(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/tasks/abc"},
		{http.MethodPost, "/api/tasks/abc/run"},
		{http.MethodGet, "/api/tasks/abc/logs"},
	}
	for _, tt := range tests {
		resp := doReq(t, tt.method, ts.URL+tt.path, nil)
		r := decodeResp(t, resp)

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s %s: HTTP %d, want 400", tt.method, tt.path, resp.StatusCode)
		}
		if r.Code != ErrCodeValidation {
			t.Errorf("%s %s: code=%d, want %d", tt.method, tt.path, r.Code, ErrCodeValidation)
		}
	}
}

// --- CORS Tests ---

func TestServer_CORS_Preflight(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	resp := doReq(t, http.MethodOptions, ts.URL+"/api/tasks", nil)

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("OPTIONS: HTTP %d, want 204", resp.StatusCode)
	}

	if v := resp.Header.Get("Access-Control-Allow-Origin"); v != "*" {
		t.Errorf("Access-Control-Allow-Origin: %q, want *", v)
	}
	if v := resp.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(v, "GET") {
		t.Errorf("Access-Control-Allow-Methods: %q, should contain GET", v)
	}
	if v := resp.Header.Get("Access-Control-Allow-Headers"); !strings.Contains(v, "Content-Type") {
		t.Errorf("Access-Control-Allow-Headers: %q, should contain Content-Type", v)
	}
}

func TestServer_CORS_HeadersOnNormalRequest(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	resp := doReq(t, http.MethodGet, ts.URL+"/api/tasks", nil)

	if v := resp.Header.Get("Access-Control-Allow-Origin"); v != "*" {
		t.Errorf("Access-Control-Allow-Origin: %q, want *", v)
	}
}

func TestServer_CORS_PreflightOnSubresource(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	// Create a task first.
	body := map[string]any{
		"name":        "cors-test",
		"source_path": "/src",
		"output_path": "/out",
	}
	resp := postJSON(t, ts.URL+"/api/tasks", body)
	r := decodeResp(t, resp)
	data := r.Data.(map[string]any)
	taskID := int64(data["id"].(float64))

	// OPTIONS on a sub-resource.
	resp = doReq(t, http.MethodOptions, ts.URL+"/api/tasks/"+fmt.Sprintf("%d", taskID), nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("OPTIONS on task: HTTP %d, want 204", resp.StatusCode)
	}
	if v := resp.Header.Get("Access-Control-Allow-Origin"); v != "*" {
		t.Errorf("Access-Control-Allow-Origin: %q, want *", v)
	}
}

// --- Method Not Allowed Test ---

func TestServer_MethodNotAllowed(t *testing.T) {
	ts, cleanup := setupIntegrationServer(t)
	defer cleanup()

	// The /run endpoint only accepts POST.
	resp := doReq(t, http.MethodGet, ts.URL+"/api/tasks/1/run", nil)

	// Go 1.22+ mux returns 405 Method Not Allowed for wrong method.
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("HTTP %d, want 405", resp.StatusCode)
	}
}
