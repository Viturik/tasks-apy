package memory

import (
    "errors"
    "sort"
    "sync"
    "time"

    "tasks-api/internal/models"
)

var ErrNotFound = errors.New("task not found")

type Store struct {
    mu     sync.RWMutex
    nextID int
    tasks  map[int]models.Task
}

func New() *Store {
    return &Store{
        nextID: 1,
        tasks:  make(map[int]models.Task),
    }
}

func (s *Store) List() []models.Task {
    s.mu.RLock()
    defer s.mu.RUnlock()

    res := make([]models.Task, 0, len(s.tasks))
    for _, t := range s.tasks {
        res = append(res, t)
    }

    //сортировка по id
    sort.Slice(res, func(i, j int) bool { return res[i].ID < res[j].ID })
    return res
}

func (s *Store) Create(t models.Task) (models.Task, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    t.ID = s.nextID
    s.nextID++

    if t.CreatedAt == "" {
        t.CreatedAt = time.Now().UTC().Format(time.RFC3339)
    }
    s.tasks[t.ID] = t
    return t, nil
}

func (s *Store) Get(id int) (models.Task, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    t, ok := s.tasks[id]
    return t, ok
}

func (s *Store) Update(id int, t models.Task) (models.Task, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    old, ok := s.tasks[id]
    if !ok {
        return models.Task{}, ErrNotFound
    }

    t.ID = id
    if t.CreatedAt == "" {
        t.CreatedAt = old.CreatedAt
    }

    s.tasks[id] = t
    return t, nil
}

func (s *Store) Delete(id int) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, ok := s.tasks[id]; !ok {
        return ErrNotFound
    }
    delete(s.tasks, id)
    return nil
}
