package store

import "sync"

type User struct {
	ID    int
	Name  string
	Email string
}

// UserReader is a focused interface for the read side only.
// Code that only needs to query users should depend on this — not on the full store.
type UserReader interface {
	GetAll() []User
	GetByID(id int) (User, bool)
}

// UserWriter is a focused interface for the write side only.
type UserWriter interface {
	Save(u User) User
	Delete(id int) bool
}

// UserStore embeds both UserReader and UserWriter.
// Any type satisfying UserStore must implement all four methods.
// Code that needs full read+write access depends on this composite interface.
type UserStore interface {
	UserReader
	UserWriter
}

// MemoryStore is a concrete implementation of UserStore backed by a map.
type MemoryStore struct {
	mu     sync.Mutex
	users  map[int]User
	nextID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{users: make(map[int]User), nextID: 1}
}

func (s *MemoryStore) GetAll() []User {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}

func (s *MemoryStore) GetByID(id int) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	return u, ok
}

func (s *MemoryStore) Save(u User) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	u.ID = s.nextID
	s.nextID++
	s.users[u.ID] = u
	return u
}

func (s *MemoryStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.users[id]
	delete(s.users, id)
	return ok
}
