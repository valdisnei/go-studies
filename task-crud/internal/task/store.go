package task

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type Store struct {
	mu     sync.RWMutex
	tasks  []Task
	nextID int
	Path   string
}

func New(path string) (*Store, error) {
	s := &Store{Path: path, nextID: 1}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, &s.tasks); err != nil {
		return nil, err
	}

	for _, t := range s.tasks {
		if t.ID >= s.nextID {
			s.nextID = t.ID + 1
		}
	}
	return s, nil
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s.tasks, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0644)
}

func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Task, len(s.tasks))
	copy(out, s.tasks)
	return out
}

func (s *Store) Get(id int) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, t := range s.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, fmt.Errorf("task %d not found", id)
}

func (s *Store) Create(t Task) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t.ID = s.nextID
	s.nextID++
	s.tasks = append(s.tasks, t)
	if err := s.save(); err != nil {
		return Task{}, err
	}
	return t, nil
}

func (s *Store) Update(id int, title string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if id == s.tasks[i].ID {
			s.tasks[i].Title = title
			if err := s.save(); err != nil {
				return Task{}, err
			}
			return s.tasks[i], nil
		}
	}
	return Task{}, fmt.Errorf("Task (%d) not found", id)
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if id == s.tasks[i].ID {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			if err := s.save(); err != nil {
				return err
			}
			return nil
		}
	}
	return fmt.Errorf("Task (%d) not found", id)
}
