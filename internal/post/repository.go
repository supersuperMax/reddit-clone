package post

import (
	"errors"
	"log"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Repository struct {
	posts []Post
	mu    sync.RWMutex
}

var ErrUserNotAuthor = errors.New("user is not author")
var ErrPostNotFound = errors.New("post not found")

func NewRepository() *Repository {
	return &Repository{
		posts: []Post{
			{
				ID:       "507f1f77bcf86cd799439012",
				Title:    "The Go programming language",
				Category: "programming",
				Type:     "link",
				URL:      "https://go.dev/",
				Author: Author{
					ID:       "507f1f77bcf86cd799439011",
					Username: "alice",
				},
				Score: 1,
				Votes: []Vote{
					{
						User: "507f1f77bcf86cd799439011",
						Vote: 1,
					},
				},
				Comments:         []Comment{},
				Created:          "2026-11-02T10:00:00Z",
				Views:            0,
				UpvotePercentage: 100,
			},
			{
				ID:       "507f1f77bcf86cd799439067",
				Title:    "A new Go-powered Reddit clone!",
				Category: "programming",
				Type:     "text",
				URL:      "Our new post here!",
				Author: Author{
					ID:       "507f1f77bcf86cd799439067",
					Username: "bob",
				},
				Score: 1,
				Votes: []Vote{
					{
						User: "507f1f77bcf86cd799439011",
						Vote: 1,
					},
				},
				Comments:         []Comment{},
				Created:          "2026-11-02T10:00:00Z",
				Views:            0,
				UpvotePercentage: 100,
			},
		},
	}
}

func (r *Repository) List() []Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.posts == nil {
		return []Post{}
	}
	return r.posts
}


func (r *Repository) CreatePost(authot Author, title, category, contentType, url string) Post {
	r.mu.Lock()
	defer r.mu.Unlock()

	newPost := Post{
		ID: strconv.Itoa(len(r.posts) + 1),
		Title: title,
		Category: category,
		Type: contentType,
		URL: url,
		Author: authot,
		Score: 1,
		Votes: []Vote{
			Vote{
				User: authot.ID,
				Vote: 1,
			},
		},
		Created: time.Now().Format(time.RFC3339),
		Views: 0,
		UpvotePercentage: 100,
	}

	r.posts = append(r.posts, newPost)
	return newPost
}

func (r *Repository) GetByID(id string) (Post, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range len(r.posts) {
		if id == r.posts[i].ID {
			r.posts[i].Views++
			return r.posts[i], true
		}
	}
	return Post{}, false
}

func (r *Repository) Filter(category string) []Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	res := make([]Post, 0)
	for i := range len(r.posts) {
		if r.posts[i].Category == category {
			res = append(res, r.posts[i])
		}
	}
	return res
}

func (r *Repository) GetByUsername(username string) []Post {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	posts := make([]Post, 0)

	for i := range len(r.posts) {
		if username == strings.ToLower(r.posts[i].Author.Username) {
			posts = append(posts, r.posts[i])
		}
	}

	return posts
}

func (r *Repository) DeletePost(postID, userID string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for i := range len(r.posts) {
		if post := r.posts[i]; post.ID == postID {
			if post.Author.ID != userID {
				return ErrUserNotAuthor
			}
			r.posts = slices.Delete(r.posts, i, i+1)
			return nil
		}
	}
	return ErrPostNotFound
}

func (r *Repository) AddComment(postID,comment string, author Author) (Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for i := range len(r.posts) {
		if r.posts[i].ID == postID {
			newComment := Comment{
				ID: strconv.Itoa(len(r.posts[i].Comments) + 1),
				Author: author,
				Body: comment,
				Created: time.Now().Format(time.RFC3339),
			}

			r.posts[i].Comments = append(r.posts[i].Comments, newComment)
			return r.posts[i], nil
		}
	}
	return Post{}, ErrPostNotFound
}

func (r *Repository) DeleteComment(postID, commentID string, user Author) (Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range len(r.posts) {
		if post := r.posts[i]; postID == post.ID {
			if post.Author.ID != user.ID {
				return Post{}, ErrUserNotAuthor
			}
			r.posts[i].Comments = slices.Delete(r.posts[i].Comments, i, i+1)
			return r.posts[i], nil
		}
	}
	return Post{}, ErrPostNotFound
}

func (r *Repository) findPost(postID string) (*Post, bool) {
	// без мьютекса
	for i := range len(r.posts) {
		if r.posts[i].ID == postID {
			return &r.posts[i], true
		}
	}
	return nil, false
}

func (r *Repository) UpVote(postID string, user Author) (Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	curPost, ok := r.findPost(postID)

	if !ok {
		return Post{}, ErrPostNotFound
	}

	upvotes := 100 * curPost.UpvotePercentage * float32(len(curPost.Votes))

	for i, vote := range curPost.Votes {
		// уже проголосовали за этот пост
		if vote.User == user.ID {
			log.Println("UpVote: уже голосовали")
			curPost.Votes[i].Vote = 1

			// если до этого был DownVote - обновляем
			if vote.Vote < 0 {
				log.Println("но до этого был Downvote")
				curPost.Score++
				curPost.UpvotePercentage = 100 * (upvotes + 1) / float32(len(curPost.Votes))
			}

			return *curPost, nil
		}
	}

	log.Println("Upvote: не проголосовали, добавляем новый голос")
	newVote := Vote{User: user.ID, Vote: 1}
	curPost.Score++
	curPost.Votes = append(curPost.Votes, newVote)
	curPost.UpvotePercentage = 100 * (upvotes + 1) / float32(len(curPost.Votes))

	return *curPost, nil
}

func (r *Repository) UnVote(postID string, user Author) (Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	curPost, ok := r.findPost(postID)

	if !ok {
		return Post{}, ErrPostNotFound
	}

	upvotes := 100 * curPost.UpvotePercentage * float32(len(curPost.Votes))

	for i, vote := range curPost.Votes {
		// уже проголосовали за этот пост
		if vote.User == user.ID {
			log.Println("отменяем голос:", vote.Vote)
			curPost.Score -= vote.Vote
			curPost.UpvotePercentage = 100 * (upvotes - float32(vote.Vote)) / float32(len(curPost.Votes))
			
			curPost.Votes = slices.Replace(curPost.Votes, i, i+1)

			return *curPost, nil
		}
	}

	log.Println("отменяли голос, но мы не голосовали")
	return *curPost, nil
}

func (r *Repository) DownVote(postID string, user Author) (Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	curPost, ok := r.findPost(postID)

	if !ok {
		return Post{}, ErrPostNotFound
	}

	upvotes := 100 * curPost.UpvotePercentage * float32(len(curPost.Votes))

	for i, vote := range curPost.Votes {
		// уже проголосовали за этот пост
		if vote.User == user.ID {
			log.Println("DownVote: уже голосовали")
			curPost.Votes[i].Vote = -1

			// если до этого был UpVote - обновляем
			if vote.Vote > 0 {
				log.Println("но до этого был Upvote")
				curPost.Score--
				curPost.UpvotePercentage = 100 * (upvotes - 1) / float32(len(curPost.Votes))
			}

			return *curPost, nil
		}
	}
	log.Println("Downvote: не проголосовали, добавляем новый голос")
	newVote := Vote{User: user.ID, Vote: -1}
	curPost.Score--
	curPost.Votes = append(curPost.Votes, newVote)
	curPost.UpvotePercentage = 100 * (upvotes - 1) / float32(len(curPost.Votes))

	return *curPost, nil
}