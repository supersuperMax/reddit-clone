package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"redditclone/internal/user"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
)

type UserRepository interface {
	Create(username, password string) (user.User, error)
	Read(username, password string) (user.User, error)
}

type AuthHandler struct {
	users  UserRepository
	secret []byte
}

func NewAuthHandler(users UserRepository, secret []byte) *AuthHandler {
	return &AuthHandler{users: users, secret: secret}
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Claims struct {
	User user.User `json:"user"`
	jwt.RegisteredClaims
}

func (u *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var form *credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		// log.Println("message: bad request 1")
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	// Reject trailing data and multiple JSON objects.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		// log.Println("message: bad request 2")
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`); !usernameRegex.MatchString(form.Username) {
		// log.Println("username: must be 1-32 letters, digits, underscores or hyphens")
		writeJSON(w, http.StatusBadRequest, map[string]string{"username": "must be 1-32 letters, digits, underscores or hyphens"})
		return
	}

	if utf8.RuneCountInString(form.Password) < 8 || len(form.Password) > 72 {
		// log.Println("password: must be at least 8 characters and at most 72 bytes")
		writeJSON(w, http.StatusBadRequest, map[string]string{"password": "must be at least 8 characters and at most 72 bytes"})
		return
	}

	newUser, err := u.users.Create(form.Username, form.Password)
	if errors.Is(err, user.ErrUsernameTaken) {
		// log.Println("username: already exists")
		writeJSON(w, http.StatusBadRequest, map[string]string{"username": "already exists"})
		return
	}
	if err != nil {
		// log.Println("message: internal server error")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
		return
	}

	now := time.Now()
	claims := &Claims{
		User: newUser,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.AddDate(0, 0, 7)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(u.secret)
	if err != nil {
		// log.Printf("sign token: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"token": "cannot sign token"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"token": tokenString})
}


func (u *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var form *credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`); !usernameRegex.MatchString(form.Username) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"username": "must be 1-32 letters, digits, underscores or hyphens"})
		return
	}

	if utf8.RuneCountInString(form.Password) < 8 || len(form.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"password": "must be at least 8 characters and at most 72 bytes"})
		return
	}

	newUser, err := u.users.Read(form.Username, form.Password)
	if errors.Is(err, user.ErrUserNotFound) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"username": "already exists"})
		return
	}
	if errors.Is(err, user.ErrIncorrectPassword) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"username": "already exists"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
		return
	}

	now := time.Now()
	claims := &Claims{
		User: newUser,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.AddDate(0, 0, 7)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(u.secret)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"token": "cannot sign token"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"token": tokenString})
}

func (u *AuthHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "unauthorized 1",
			})
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(t *jwt.Token) (any, error) {
			return u.secret, nil
		})
		if err != nil || !token.Valid {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "unauthorized 2",
			})
			return
		}
		
		ctx := context.WithValue(r.Context(), "user", claims.User)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}
