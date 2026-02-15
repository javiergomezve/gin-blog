package post

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
)

type Post struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string        `bson:"title" json:"title"`
	Slug        string        `bson:"slug" json:"slug"`
	Content     string        `bson:"content" json:"content"`
	Excerpt     string        `bson:"excerpt" json:"excerpt"`
	AuthorID    bson.ObjectID `bson:"author_id" json:"author_id"`
	CategoryID  bson.ObjectID `bson:"category_id" json:"category_id"`
	Tags        []string      `bson:"tags" json:"tags"`
	Status      Status        `bson:"status" json:"status"`
	PublishedAt time.Time     `bson:"published_at,omitempty" json:"published_at,omitempty"`
	CreatedAt   time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at" json:"updated_at"`
}
