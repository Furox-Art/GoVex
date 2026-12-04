package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Task represents a single item on the TaskBoard.
// Status is derived from Done via Task.Status() so the two can never drift out of sync.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Status returns the human-readable status label derived from Done.
func (t Task) Status() string {
	if t.Done {
		return "Terminée"
	}
	return "En cours"
}

// Store is a thread-safe, atomically persisted task repository (zero external deps).
type Store struct {
	mu     sync.RWMutex
	path   string
	nextID int
	tasks  []Task
}

var (
	defaultOnce  sync.Once
	defaultStore *Store
)

// DefaultStore returns the singleton task store persisted in tasks.json.
func DefaultStore() *Store {
	defaultOnce.Do(func() {
		defaultStore = NewStore("tasks.json")
	})
	return defaultStore
}

// NewStore loads tasks from path or seeds initial demo tasks if the file does not exist.
func NewStore(path string) *Store {
	s := &Store{path: path, nextID: 1}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &s.tasks); err == nil && len(s.tasks) > 0 {
			for _, t := range s.tasks {
				if t.ID >= s.nextID {
					s.nextID = t.ID + 1
				}
			}
			return s
		}
	}

	s.tasks = []Task{
		{ID: 1, Title: "Concevoir le compilateur Vex (.gox → .go)", Done: true},
		{ID: 2, Title: "Connecter le pont temps réel WebSocket + @js[T]", Done: true},
		{ID: 3, Title: "Enregistrer la vidéo démo 60s pour r/golang", Done: false},
	}
	s.nextID = 4
	_ = s.saveLocked()
	return s
}

func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make([]Task, len(s.tasks))
	copy(cp, s.tasks)
	return cp
}

func (s *Store) Create(title string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Task{
		ID:    s.nextID,
		Title: title,
		Done:  false,
	}
	prev := s.tasks
	s.tasks = append(s.tasks, t)
	if err := s.saveLocked(); err != nil {
		s.tasks = prev
		return Task{}, err
	}
	s.nextID++
	return t, nil
}

func (s *Store) Toggle(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Done = !s.tasks[i].Done
			if err := s.saveLocked(); err != nil {
				s.tasks[i].Done = !s.tasks[i].Done
				return err
			}
			return nil
		}
	}
	return nil
}

func (s *Store) Rename(id int, title string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			prevTitle := s.tasks[i].Title
			s.tasks[i].Title = title
			if err := s.saveLocked(); err != nil {
				s.tasks[i].Title = prevTitle
				return err
			}
			return nil
		}
	}
	return nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			prev := append([]Task(nil), s.tasks...)
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			if err := s.saveLocked(); err != nil {
				s.tasks = prev
				return err
			}
			return nil
		}
	}
	return nil
}

// saveLocked writes tasks atomically using a temp file in the same directory + fsync + os.Rename.
func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(s.tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal tasks: %w", err)
	}

	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}
