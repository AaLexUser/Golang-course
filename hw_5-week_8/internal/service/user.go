package service

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"uuid"

	"hw5/internal/domain"
)

type InMemoryUserService struct {
	mu    sync.RWMutex
	users map[string]domain.User
}

func NewInMemoryUserService() *InMemoryUserService {
	return &InMemoryUserService{
		users: make(map[string]domain.User),
	}
}

func (s *InMemoryUserService) Get(_ context.Context) ([]domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]domain.User, 0, len(s.users))
	for _, u := range s.users {
		users = append(users, u)
	}
	slices.SortFunc(users, func(a, b domain.User) int {
		return cmp.Compare(a.ID, b.ID)
	})

	return users, nil
}

func (s *InMemoryUserService) GetById(_ context.Context, id string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}

	return u, nil
}

func (s *InMemoryUserService) Create(_ context.Context, id string, input domain.CreateUser) (domain.User, error) {
	if id == "" {
		id = uuid.NewV7().String()
	}

	user := domain.User{
		ID:   id,
		Name: input.Name,
		Age:  input.Age,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.users[user.ID] = user
	return user, nil
}

func (s *InMemoryUserService) Update(_ context.Context, id string, user domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return domain.ErrUserNotFound
	}

	user.ID = id
	s.users[id] = user
	return nil
}

func (s *InMemoryUserService) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return domain.ErrUserNotFound
	}

	delete(s.users, id)
	return nil
}
