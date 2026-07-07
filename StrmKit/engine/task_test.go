package engine

import (
	"path/filepath"
	"testing"
)

func setupTaskStore(t *testing.T) (*TaskStore, func()) {
	t.Helper()
	db, err := NewDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	return NewTaskStore(db), func() { db.Close() }
}

func TestTaskStore_CreateAndGet(t *testing.T) {
	store, cleanup := setupTaskStore(t)
	defer cleanup()

	task := &Task{
		Name:             "测试电影库",
		SourcePath:       "/mnt/media/movies",
		OutputPath:       "/mnt/strm/movies",
		StrmTemplate:     "{base_url}/{relative_path}",
		TemplateVars:     map[string]string{"base_url": "http://192.168.1.100:8080"},
		FilterExtensions: []string{".mp4", ".mkv", ".ts"},
		MinSizeMB:        10,
		CompanionFiles:   []string{".srt", ".ass", ".nfo", ".jpg"},
		Incremental:      true,
		SyncDelete:       true,
		Enabled:          true,
	}

	id, err := store.Create(task)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id == 0 {
		t.Fatal("expected non-zero id")
	}

	got, err := store.Get(id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != task.Name {
		t.Errorf("name: got %q, want %q", got.Name, task.Name)
	}
	if got.SourcePath != task.SourcePath {
		t.Errorf("sourcePath: got %q, want %q", got.SourcePath, task.SourcePath)
	}
	if len(got.FilterExtensions) != 3 {
		t.Errorf("filterExts: got %d, want 3", len(got.FilterExtensions))
	}
}

func TestTaskStore_List(t *testing.T) {
	store, cleanup := setupTaskStore(t)
	defer cleanup()

	for i := 0; i < 3; i++ {
		_, err := store.Create(&Task{Name: "test", SourcePath: "/src", OutputPath: "/out"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
	}

	tasks, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != 3 {
		t.Errorf("got %d tasks, want 3", len(tasks))
	}
}

func TestTaskStore_Delete(t *testing.T) {
	store, cleanup := setupTaskStore(t)
	defer cleanup()

	id, _ := store.Create(&Task{Name: "to-delete", SourcePath: "/src", OutputPath: "/out"})
	if err := store.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	_, err := store.Get(id)
	if err == nil {
		t.Fatal("expected error getting deleted task")
	}
}
