package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"strmkit/engine"
)

func setupTestServer(t *testing.T) (*Server, func()) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	srv := NewServer(eng, ":0")
	return srv, func() { eng.Close() }
}

func formatInt(n int64) string {
	return strconv.FormatInt(n, 10)
}

// ---- Task CRUD ----

func TestHandleCreate(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	body := `{"name":"test","source_path":"/src","output_path":"/out"}`
	r := httptest.NewRequest("POST", "/api/tasks", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.handleCreate(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200, body: %s", w.Code, w.Body.String())
	}

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Code != 0 {
		t.Errorf("code: got %d", resp.Code)
	}
}

func TestHandleCreate_ValidationError(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	body := `{"name":""}`
	r := httptest.NewRequest("POST", "/api/tasks", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.handleCreate(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want 400", w.Code)
	}
}

func TestHandleList(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	// pre-create a task
	srv.eng.TaskStore().Create(&engine.Task{Name: "t1", SourcePath: "/s", OutputPath: "/o"})

	r := httptest.NewRequest("GET", "/api/tasks", nil)
	w := httptest.NewRecorder()
	srv.handleList(w, r)

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Code != 0 {
		t.Fatalf("code: got %d", resp.Code)
	}
	tasks := resp.Data.([]interface{})
	if len(tasks) != 1 {
		t.Errorf("len: got %d, want 1", len(tasks))
	}
}

func TestHandleGet_NotFound(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	r := httptest.NewRequest("GET", "/api/tasks/999", nil)
	r.SetPathValue("id", "999")
	w := httptest.NewRecorder()

	srv.handleGet(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("status: got %d, want 404", w.Code)
	}
}

func TestHandleDelete(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	id, _ := srv.eng.TaskStore().Create(&engine.Task{Name: "t", SourcePath: "/s", OutputPath: "/o"})
	idStr := formatInt(id)
	r := httptest.NewRequest("DELETE", "/api/tasks/"+idStr, nil)
	r.SetPathValue("id", idStr)
	w := httptest.NewRecorder()

	srv.handleDelete(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}

	// verify deleted
	r2 := httptest.NewRequest("GET", "/api/tasks/"+idStr, nil)
	r2.SetPathValue("id", idStr)
	w2 := httptest.NewRecorder()
	srv.handleGet(w2, r2)
	if w2.Code != http.StatusNotFound {
		t.Error("task should be deleted")
	}
}

func TestHandleUpdate(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	id, _ := srv.eng.TaskStore().Create(&engine.Task{Name: "t", SourcePath: "/s", OutputPath: "/o"})

	body := `{"name":"new-name","enabled":false}`
	idStr := formatInt(id)
	r := httptest.NewRequest("PUT", "/api/tasks/"+idStr, strings.NewReader(body))
	r.SetPathValue("id", idStr)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.handleUpdate(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", w.Code)
	}

	// verify updated
	task, _ := srv.eng.TaskStore().Get(id)
	if task.Name != "new-name" {
		t.Errorf("name: got %q, want new-name", task.Name)
	}
	if task.Enabled {
		t.Error("should be disabled")
	}
}

// ---- Run + Logs ----

func TestHandleRun(t *testing.T) {
	srcDir := t.TempDir()
	outDir := t.TempDir()

	srv, cleanup := setupTestServer(t)
	defer cleanup()

	id, _ := srv.eng.TaskStore().Create(&engine.Task{
		Name:             "run-test",
		SourcePath:       srcDir,
		OutputPath:       outDir,
		FilterExtensions: []string{".mp4"},
		Enabled:          true,
	})

	idStr := formatInt(id)
	r := httptest.NewRequest("POST", "/api/tasks/"+idStr+"/run", nil)
	r.SetPathValue("id", idStr)
	w := httptest.NewRecorder()

	srv.handleRun(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200, body: %s", w.Code, w.Body.String())
	}
}

func TestHandleRun_Disabled(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	id, _ := srv.eng.TaskStore().Create(&engine.Task{
		Name:       "disabled",
		SourcePath: "/src",
		OutputPath: "/out",
		Enabled:    false,
	})

	idStr := formatInt(id)
	r := httptest.NewRequest("POST", "/api/tasks/"+idStr+"/run", nil)
	r.SetPathValue("id", idStr)
	w := httptest.NewRecorder()

	srv.handleRun(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want 400", w.Code)
	}
}

func TestHandleLogs(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	id, _ := srv.eng.TaskStore().Create(&engine.Task{Name: "t", SourcePath: "/s", OutputPath: "/o", Enabled: true})
	srv.eng.Run(id) // produce a log entry

	idStr := formatInt(id)
	r := httptest.NewRequest("GET", "/api/tasks/"+idStr+"/logs", nil)
	r.SetPathValue("id", idStr)
	w := httptest.NewRecorder()

	srv.handleLogs(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d", w.Code)
	}

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)
	logs := resp.Data.([]interface{})
	if len(logs) == 0 {
		t.Error("expected at least 1 log entry")
	}
}
