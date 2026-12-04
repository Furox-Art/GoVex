package services

import (
	"encoding/json"
	"os"
	"sync"
)

// Task represents a single item on the TaskBoard.
type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Done   bool   `json:"done"`
	Status string `json:"status"`
}

// Store is a thread-safe, file-backed task repository (zero external deps).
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

	// Seed clean showcase tasks
	s.tasks = []Task{
		{ID: 1, Title: "Concevoir le compilateur Vex (.gox → .go)", Done: true, Status: "Terminée"},
		{ID: 2, Title: "Connecter le pont temps réel WebSocket + @js[T]", Done: true, Status: "Terminée"},
		{ID: 3, Title: "Enregistrer la vidéo démo 60s pour r/golang", Done: false, Status: "En cours"},
	}
	s.nextID = 4
	s.saveLocked()
	return s
}

func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make([]Task, len(s.tasks))
	copy(cp, s.tasks)
	return cp
}

func (s *Store) Create(title string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Task{
		ID:     s.nextID,
		Title:  title,
		Done:   false,
		Status: "En cours",
	}
	s.nextID++
	s.tasks = append(s.tasks, t)
	s.saveLocked()
	return t
}

func (s *Store) Toggle(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Done = !s.tasks[i].Done
			if s.tasks[i].Done {
				s.tasks[i].Status = "Terminée"
			} else {
				s.tasks[i].Status = "En cours"
			}
			s.saveLocked()
			return
		}
	}
}

func (s *Store) Rename(id int, title string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Title = title
			s.saveLocked()
			return
		}
	}
}

func (s *Store) Delete(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			s.saveLocked()
			return
		}
	}
}

func (s *Store) saveLocked() {
	if s.path == "" {
		return
	}
	data, err := json.MarshalIndent(s.tasks, "", "  ")
	if err == nil {
		_ = os.WriteFile(s.path, data, 0o644)
	}
}
