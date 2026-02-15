package post

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Repository interface {
	List(ctx context.Context) ([]Post, error)
	GetBySlug(ctx context.Context, slug string) (*Post, error)
	GetByID(ctx context.Context, id bson.ObjectID) (*Post, error)
	Create(ctx context.Context, p *Post) error
	Publish(ctx context.Context, id bson.ObjectID) error
	ListByAuthor(ctx context.Context, authorID bson.ObjectID) ([]Post, error)
}
