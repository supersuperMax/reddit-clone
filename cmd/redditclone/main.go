package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"redditclone/internal/handler"
	"redditclone/internal/post"
	"redditclone/internal/user"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	// log.Println("secret: ", secret)
	if secret == "" {
		log.Fatal("set JWT_SECRET before starting the server")
	}

	mux := http.NewServeMux()
	posts := post.NewRepository()
	users := user.NewUserRepository()

	staticDir := "static"

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		log.Println("serving favicon")
		http.ServeFile(w, r, filepath.Join(staticDir, "html", "favicon.ico"))
	})

	mux.HandleFunc("GET /manifest.json", func(w http.ResponseWriter, r *http.Request) {
		log.Println("manifest")
		http.ServeFile(w, r, filepath.Join(staticDir, "html", "manifest.json"))
	})

	mux.Handle("/api", http.NotFoundHandler())

	postHandler := handler.NewPostHandler(posts)
	mux.HandleFunc("/api/posts", postHandler.List)
	mux.HandleFunc("/api/posts/{$}", postHandler.List)
	mux.HandleFunc("/api/posts/{postCategory}", postHandler.Filter)
	mux.HandleFunc("/api/post/{postID}", postHandler.Get)

	UserHandler := handler.NewAuthHandler(users, []byte(secret))
	mux.HandleFunc("/api/register", UserHandler.Register)
	mux.HandleFunc("/api/login", UserHandler.Login)

	mux.Handle("POST /api/posts", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.Create)))
	mux.Handle("POST /api/posts/{$}", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.Create)))

	mux.HandleFunc("/api/user/{username}", postHandler.GetUsersPosts)
	mux.Handle("DELETE /api/post/{postID}", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.DeletePost)))
	mux.Handle("POST /api/post/{postID}", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.AddComment)))
	mux.Handle("DELETE /api/post/{postID}/{commentID}", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.DeleteComment)))

	mux.Handle("GET /api/post/{postID}/upvote", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.UpVotePost)))
	mux.Handle("GET /api/post/{postID}/unvote", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.UnVotePost)))
	mux.Handle("GET /api/post/{postID}/downvote", UserHandler.AuthMiddleware(http.HandlerFunc(postHandler.DownVotePost)))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		log.Println("serve index.html")
		http.ServeFile(w, r, filepath.Join(staticDir, "html", "index.html"))
	})

	log.Println("starting server on 8080")
	http.ListenAndServe(":8080", mux)
}
