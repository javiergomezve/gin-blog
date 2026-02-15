package handlers

import (
	"encoding/json"
	"net/http"

	"blog/internal/comment"
	"blog/internal/post"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type CommentHandler struct {
	Repo     comment.Repository
	PostRepo post.Repository
}

func (h *CommentHandler) ListByPost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	p, err := h.PostRepo.GetBySlug(r.Context(), slug)
	if err != nil {
		http.Error(w, "post not found", http.StatusNotFound)
		return
	}

	comments, err := h.Repo.ListByPost(r.Context(), p.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	p, err := h.PostRepo.GetBySlug(r.Context(), slug)
	if err != nil {
		http.Error(w, "post not found", http.StatusNotFound)
		return
	}

	var c comment.Comment
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	c.PostID = p.ID

	// TODO: obtener AuthorID del contexto de autenticación
	if c.AuthorID.IsZero() {
		c.AuthorID = bson.NewObjectID()
	}

	if err := h.Repo.Create(r.Context(), &c); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
}
