package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"task-crud/internal/task"
	"testing"
)

type fakeStore struct {
	tasks     []task.Task
	createErr error
}

func (f *fakeStore) List() []task.Task {
	return f.tasks
}
func (f *fakeStore) Create(t task.Task) (task.Task, error) {
	if f.createErr != nil {
		return task.Task{}, f.createErr
	}
	t.ID = len(f.tasks) + 1
	f.tasks = append(f.tasks, t)
	return t, nil
}
func (f *fakeStore) Get(id int) (task.Task, error) {
	return task.Task{}, errors.New("not found")
}
func (f *fakeStore) Update(id int, title string) (task.Task, error) {
	return task.Task{}, nil
}
func (f *fakeStore) Delete(id int) error {
	return nil
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	store, err := task.New(filepath.Join(t.TempDir(), "tasks.json"))
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	return NewServer(store)
}

func TestCreateTaskStoreFailure(t *testing.T) {
	t.Parallel()

	srv := NewServer(&fakeStore{createErr: errors.New("disk full")})

	body := strings.NewReader(`{"title":"valid task"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()

	srv.createTask(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, want 500", rec.Code)
	}
}

func TestCreateTask(t *testing.T) {
	t.Parallel()

	body := strings.NewReader(`{"title":"test task","done":false}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()

	srv := newTestServer(t)
	srv.createTask(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusCreated)
	}

	var created task.Task
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}

	if created.Title != "test task" {
		t.Fatalf("got title %q, want %q", created.Title, "test task")
	}

	if created.ID == 0 {
		t.Error("expected a generated ID, got 0")
	}

}

func TestListTasks(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()

	srv := newTestServer(t)
	srv.listTasks(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("got Content-Type %q, want %q", ct, "application/json")
	}

	var got []task.Task
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	t.Logf("decoded %d tasks", len(got))
}

func TestGetTaskNotFound(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/tasks/999", nil)
	req.SetPathValue("id", "999")
	rec := httptest.NewRecorder()

	srv.getTask(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRequiredTitle(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	body := strings.NewReader(`{"title": null,"done":false}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()

	srv.createTask(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestPostTaskInvalidJson(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	body := strings.NewReader(`{}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()

	srv.createTask(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	t.Parallel()

	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	recoveryMiddleware(panicHandler).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("got status %d want 500", rec.Code)
	}
}
