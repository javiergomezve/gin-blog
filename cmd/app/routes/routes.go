package routes

import (
	"net/http"

	"blog/cmd/app/handlers"
	"blog/internal/middleware"
)

func NewMux() http.Handler {
	mux := http.NewServeMux()

	// Rutas públicas (sin auth)
	mux.HandleFunc("GET /v1/posts", handlers.PostList)
	mux.HandleFunc("GET /v1/posts/{slug}", handlers.PostGetBySlug)
	mux.HandleFunc("GET /v1/posts/{slug}/comments", handlers.CommentListByPost)
	mux.HandleFunc("GET /v1/categories", handlers.CategoryList)
	mux.HandleFunc("GET /v1/tags", handlers.TagList)

	// Rutas protegidas (con auth)
	mux.HandleFunc("POST /v1/posts", handlers.PostCreate)
	mux.HandleFunc("POST /v1/posts/{slug}/comments", handlers.CommentCreate)
	mux.HandleFunc("POST /v1/categories", handlers.CategoryCreate)
	mux.HandleFunc("POST /v1/tags", handlers.TagCreate)
	mux.HandleFunc("POST /v1/users", handlers.UserCreate)
	mux.HandleFunc("GET /v1/users", handlers.UserList)

	// Cadena de middleware: Values → RequestLogger → Auth (para POST)
	// Para simplificar, Auth se aplica a nivel de handler en rutas POST.
	// En producción se usaría un router que soporte grupos de middleware.
	var handler http.Handler = mux
	handler = middleware.RequestLogger(handler)
	handler = middleware.Values(handler)

	return handler
}
