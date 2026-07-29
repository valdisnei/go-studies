package task_test

import (
	"fmt"
	"path/filepath"
	"sync"
	"task-crud/internal/task"
	"testing"
)

func TestConcurrentCreates(t *testing.T) {
	t.Parallel()

	store, err := task.New(filepath.Join(t.TempDir(), "tasks.json"))
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	const n = 50
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := store.Create(task.Task{Title: fmt.Sprintf("task %d", i)}); err != nil {
				t.Errorf("create failed: %v", err)
			}
		}(i)
	}
	wg.Wait()

	got := store.List()
	if len(got) != n {
		t.Errorf("got %d tasks, want %d", len(got), n)
	}

	seen := make(map[int]bool)
	for _, task := range got {
		if seen[task.ID] {
			t.Errorf("duplicate ID: %d", task.ID)
		}
		seen[task.ID] = true
	}

}
func TestUpdate(t *testing.T) {
	t.Parallel()

	store, _ := task.New(filepath.Join(t.TempDir(), "tasks.json"))
	created, _ := store.Create(task.Task{Title: "original"})

	updated, err := store.Update(created.ID, "changed")
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.Title != "changed" {
		t.Errorf("updated %q, want %q", updated.Title, "changed")
	}

	reloaded, _ := task.New(store.Path)
	got, err := reloaded.Get(created.ID)
	if err != nil {
		t.Fatalf("not found after reload: %v", err)
	}
	if got.Title != "changed" {
		t.Errorf("after reload got %q, want %q", got.Title, "changed")
	}
}

func TestDelete(t *testing.T) {
	t.Parallel()

	store, _ := task.New(filepath.Join(t.TempDir(), "tasks.json"))
	a, _ := store.Create(task.Task{Title: "a"})
	store.Create(task.Task{Title: "b"})
	store.Create(task.Task{Title: "c"})

	if err := store.Delete(a.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if len(store.List()) != 2 {
		t.Errorf("got %d tasks, want 2", len(store.List()))
	}

	if err := store.Delete(9999); err == nil {
		t.Error("expected error deleting no-existent task")
	}
}
