package routes

import (
	"blog/cmd/app/handlers"
	"blog/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Post     *handlers.PostHandler
	User     *handlers.UserHandler
	Comment  *handlers.CommentHandler
	Category *handlers.CategoryHandler
	Tag      *handlers.TagHandler
}

func NewRouter(h Handlers) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Values(), middleware.RequestLogger(), gin.Recovery())

	v1 := r.Group("/v1")
	{
		// Rutas públicas
		v1.GET("/posts", h.Post.List)
		v1.GET("/posts/:slug", h.Post.GetBySlug)
		v1.GET("/posts/:slug/comments", h.Comment.ListByPost)
		v1.GET("/categories", h.Category.List)
		v1.GET("/tags", h.Tag.List)

		// Rutas protegidas
		auth := v1.Group("")
		auth.Use(middleware.Auth())
		{
			auth.POST("/posts", h.Post.Create)
			auth.POST("/posts/:slug/comments", h.Comment.Create)
			auth.POST("/categories", h.Category.Create)
			auth.POST("/tags", h.Tag.Create)
			auth.POST("/users", h.User.Create)
			auth.GET("/users", h.User.List)
		}
	}

	return r
}
