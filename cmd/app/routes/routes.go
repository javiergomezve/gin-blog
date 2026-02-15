package routes

import (
	"net/http"

	"blog/cmd/app/handlers"
	"blog/internal/middleware"
)

type Handlers struct {
	Post     *handlers.PostHandler
	User     *handlers.UserHandler
	Comment  *handlers.CommentHandler
	Category *handlers.CategoryHandler
	Tag      *handlers.TagHandler
}

func NewMux(h Handlers) http.Handler {
	mux := http.NewServeMux()

	// Rutas públicas (sin auth)
	mux.HandleFunc("GET /v1/posts", h.Post.List)
	mux.HandleFunc("GET /v1/posts/{slug}", h.Post.GetBySlug)
	mux.HandleFunc("GET /v1/posts/{slug}/comments", h.Comment.ListByPost)
	mux.HandleFunc("GET /v1/categories", h.Category.List)
	mux.HandleFunc("GET /v1/tags", h.Tag.List)

	// Rutas protegidas (con auth)
	mux.HandleFunc("POST /v1/posts", h.Post.Create)
	mux.HandleFunc("POST /v1/posts/{slug}/comments", h.Comment.Create)
	mux.HandleFunc("POST /v1/categories", h.Category.Create)
	mux.HandleFunc("POST /v1/tags", h.Tag.Create)
	mux.HandleFunc("POST /v1/users", h.User.Create)
	mux.HandleFunc("GET /v1/users", h.User.List)

	var handler http.Handler = mux
	handler = middleware.RequestLogger(handler)
	handler = middleware.Values(handler)

	return handler
}
