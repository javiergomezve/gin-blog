package handlers

import (
	"net/http"

	"blog/internal/comment"
	"blog/internal/post"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type CommentHandler struct {
	Repo     comment.Repository
	PostRepo post.Repository
}

func (h *CommentHandler) ListByPost(c *gin.Context) {
	p, err := h.PostRepo.GetBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	comments, err := h.Repo.ListByPost(c.Request.Context(), p.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, comments)
}

func (h *CommentHandler) Create(c *gin.Context) {
	p, err := h.PostRepo.GetBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var cm comment.Comment
	if err := c.ShouldBindJSON(&cm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cm.PostID = p.ID

	// TODO: obtener AuthorID del contexto de autenticación
	if cm.AuthorID.IsZero() {
		cm.AuthorID = bson.NewObjectID()
	}

	if err := h.Repo.Create(c.Request.Context(), &cm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cm)
}
