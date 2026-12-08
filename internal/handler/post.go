package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"redditclone/internal/post"
	"redditclone/internal/user"
	"regexp"
	"unicode/utf8"
)

type PostRepository interface {
	List() []post.Post
	Filter(category string) []post.Post
	GetByUsername(username string) []post.Post
	GetByID(id string) (post.Post, bool)
	CreatePost(authot post.Author, title, category, contentType, url string) post.Post
	DeletePost(postID, userID string) error
	AddComment(postID,comment string, author post.Author) (post.Post, error)
	DeleteComment(postID, commentID string, user post.Author) (post.Post, error)
	UpVote(postID string, user post.Author) (post.Post, error)
	DownVote(postID string, user post.Author) (post.Post, error)
	UnVote(postID string, user post.Author) (post.Post, error)
}

type PostHandler struct {
	posts PostRepository
}

func NewPostHandler(posts PostRepository) *PostHandler {
	return &PostHandler{posts: posts}
}

func (h *PostHandler) List(w http.ResponseWriter, _ *http.Request) {
	posts := h.posts.List()
	w.Header().Set("Conrtent-Type", "application/json")

	err := json.NewEncoder(w).Encode(posts)

	if err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) Get(w http.ResponseWriter, r *http.Request) {
	// P.S. нужно добавить валидацию postID
	post, ok := h.posts.GetByID(r.PathValue("postID"))
	w.Header().Set("Conrtent-Type", "application/json")

	// log.Println("Get post id", r.PathValue("postID"), " find status = ", ok)

	if !ok {
		w.WriteHeader(http.StatusNotFound)
		if err := json.NewEncoder(w).Encode(map[string]string{"message": "post not found"}); err != nil {
			log.Printf("encode post error: %v", err)
		}
		return
	}

	if err := json.NewEncoder(w).Encode(post); err != nil {
		log.Printf("encode post error: %v", err)
		return
	}
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(user.User)

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	var postContent *post.Post
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&postContent); err != nil || postContent == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if titleRegex := regexp.MustCompile(`^\S(?:[\s\S]*\S)?$`); !titleRegex.MatchString(postContent.Title) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{
				"location": "body",
				"param": "title",
				"msg": "must match pattern ^\\S(?:[\\s\\S]*\\S)?$",
			},
		})
		return
	}

	if l := utf8.RuneCountInString(postContent.Title);  1 > l || l > 100 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{
				"location": "body",
				"param": "title",
				"msg": "must be at most 100 characters long",
			},
		})
		return
	}

	if l := utf8.RuneCountInString(postContent.Category);  1 > l {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{
				"location": "body",
				"param": "category",
				"msg": "must be at least 1 character long",
			},
		})
		return
	}

	newPost := h.posts.CreatePost(post.Author{ID: user.ID, Username: user.Username},postContent.Title,postContent.Category, postContent.Type, postContent.URL)
	
	writeJSON(w, http.StatusCreated, newPost)
}

func (h *PostHandler) GetUsersPosts(w http.ResponseWriter, r *http.Request) {
	// фильтруем посты по userID, если юзера нет или не постов, т возвращаем пустой массив
	username := r.PathValue("username")
	
	if pattern := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`); !pattern.MatchString(username) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	// TODO добавить проверку, что user существует
	// if !ok {
	// 	writeJSON(w, http.StatusNotFound, map[string]string{"message": "user not found"})
	// 	return
	// }

	writeJSON(w, http.StatusOK, h.posts.GetByUsername(username))
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(user.User)

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postID := r.PathValue("postID")
	if postID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "invalid post id",
		})
		return
	}

	switch err := h.posts.DeletePost(postID, user.ID); err {
	case post.ErrUserNotAuthor:
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	case post.ErrPostNotFound:
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "post not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "succes",
	})
}

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(user.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	var comment *struct {
		Commet string `json:"comment"`
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&comment); err != nil || comment == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "bad request",
		})
		return
	}

	// Reject trailing data and multiple JSON objects.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		// log.Println("message: bad request 2")
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if l := utf8.RuneCountInString(comment.Commet); l < 1 || l > 2000 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": []map[string]string{
				{
					"location": "body",
					"params": "body",
					"msg": "too long comment",
			},
			},
		})
		return
	}
	
	postID := r.PathValue("postID")
	// доделать логику с добавлением комментария
	res, err := h.posts.AddComment(postID, comment.Commet, post.Author{ID: user.ID, Username: user.Username})
	if err == post.ErrPostNotFound {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "post not found",
		})
		return
	}

	writeJSON(w, http.StatusCreated, res)
}

func (h *PostHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(user.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postID := r.PathValue("postID")
	commentID := r.PathValue("commentID")
	if utf8.RuneCountInString(postID) < 1 || utf8.RuneCountInString(commentID) < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "invalid post id or comment id",
		})
	}

	res, err := h.posts.DeleteComment(postID, commentID, post.Author{ID: user.ID, Username:  user.Username})
	if err == post.ErrPostNotFound {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "post not found",
		})
		return
	}
	if err == post.ErrUserNotAuthor {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *PostHandler) Filter(w http.ResponseWriter, r *http.Request) {
	posts := h.posts.Filter(r.PathValue("postCategory"))

	if err := json.NewEncoder(w).Encode(posts); err != nil {
		log.Printf("encode post error: %v", err)
		return
	}
}

func (h *PostHandler) UpVotePost(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(user.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postId := r.PathValue("postID")

	if utf8.RuneCountInString(postId) < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "invalid post id",
		})
		return
	}

	res, err := h.posts.UpVote(postId, post.Author{ID: user.ID, Username: user.Username})

	if err == post.ErrPostNotFound {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "post not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *PostHandler) UnVotePost(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(user.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postId := r.PathValue("postID")

	if utf8.RuneCountInString(postId) < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "invalid post id",
		})
		return
	}

	res, err := h.posts.UnVote(postId, post.Author{ID: user.ID, Username: user.Username})

	if err == post.ErrPostNotFound {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "post not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *PostHandler) DownVotePost(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(user.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postId := r.PathValue("postID")

	if utf8.RuneCountInString(postId) < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "invalid post id",
		})
		return
	}

	res, err := h.posts.DownVote(postId, post.Author{ID: user.ID, Username: user.Username})

	if err == post.ErrPostNotFound {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "post not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, res)
}
