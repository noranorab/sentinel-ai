package store

import (
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/noranorab/sentinel-ai/backend/internal/domain"
)

var ErrEmailTaken = errors.New("email already registered")
var ErrUserNotFound = errors.New("user not found")

type UserStore struct {
	mu      sync.Mutex
	byID    map[string]domain.User
	byEmail map[string]string
	nextID  int
}

func NewUserStore() *UserStore {
	return &UserStore{
		byID:    make(map[string]domain.User),
		byEmail: make(map[string]string),
	}
}

func (s *UserStore) Create(email, passwordHash string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.byEmail[email]; exists {
		return domain.User{}, ErrEmailTaken
	}

	s.nextID++
	user := domain.User{
		ID:           strconv.Itoa(s.nextID),
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UTC(),
	}

	s.byID[user.ID] = user
	s.byEmail[email] = user.ID
	return user, nil
}

func (s *UserStore) GetByEmail(email string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, ok := s.byEmail[email]
	if !ok {
		return domain.User{}, ErrUserNotFound
	}
	return s.byID[id], nil
}

func (s *UserStore) GetByID(id string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.byID[id]
	if !ok {
		return domain.User{}, ErrUserNotFound
	}
	return user, nil
}
