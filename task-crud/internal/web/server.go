package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"task-crud/internal/task"
)

type Server struct {
	store Store
}

func NewServer(store Store) *Server {
	return &Server{store: store}
}

func (srv *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", srv.listTasks)
	mux.HandleFunc("POST /tasks", srv.createTask)
	mux.HandleFunc("GET /tasks/{id}", srv.getTask)
	mux.HandleFunc("PUT /tasks/{id}", srv.updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", srv.deleteTask)
	mux.Handle("/debug/pprof/", http.DefaultServeMux)
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	fmt.Println("server listening on :8080")
	return loggingMiddleware(recoveryMiddleware(mux))
}

type Store interface {
	List() []task.Task
	Get(id int) (task.Task, error)
	Create(t task.Task) (task.Task, error)
	Update(id int, title string) (task.Task, error)
	Delete(id int) error
}

func (srv *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(srv.store.List())
}
func (srv *Server) createTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var newTask task.Task
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&newTask); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(newTask.Title) == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	create, err := srv.store.Create(newTask)
	if err != nil {
		http.Error(w, "failed to create task", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(create)
}
func (srv *Server) getTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if task, err := srv.store.Get(id); err == nil {
		json.NewEncoder(w).Encode(task)
		return
	}
	http.Error(w, "task not found", http.StatusNotFound)
}

func (srv *Server) updateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var updatedTask task.Task
	if err := json.NewDecoder(r.Body).Decode(&updatedTask); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if update, err := srv.store.Update(id, updatedTask.Title); err == nil {
		json.NewEncoder(w).Encode(update)
		return
	}
	http.Error(w, "task not found", http.StatusNotFound)
}

func (srv *Server) deleteTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := srv.store.Delete(id); err == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	http.Error(w, "task not found", http.StatusNotFound)
}
