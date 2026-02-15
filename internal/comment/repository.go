package comment

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Repository interface {
	ListByPost(ctx context.Context, postID bson.ObjectID) ([]Comment, error)
	Create(ctx context.Context, c *Comment) error
}
