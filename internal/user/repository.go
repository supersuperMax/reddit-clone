package user

import (
	"errors"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type account struct {
	user         User
	passwordHash []byte
}

type Repository struct {
	mu    sync.RWMutex
	users map[string]account
}

func NewUserRepository() *Repository {
	return &Repository{users: make(map[string]account)}
}

var ErrUsernameTaken = errors.New("username already exists")
var ErrUserNotFound = errors.New("user not found")
var ErrIncorrectPassword = errors.New("incorrect password")

func (r *Repository) Create(username, password string) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	key := strings.ToLower(username)
	if _, exists := r.users[key]; exists {
		return User{}, ErrUsernameTaken
	}

	u := User{ID: strconv.Itoa(len(r.users) + 1), Username: username}
	r.users[key] = account{user: u, passwordHash: hash}
	return u, nil
}

func (r *Repository) Read(username, password string) (User, error) {
	key := strings.ToLower(username)

	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[key]
	if !exists {
		return User{}, ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword(user.passwordHash, []byte(password)); err == nil {
		return user.user, nil
	}

	return User{}, ErrIncorrectPassword
}
