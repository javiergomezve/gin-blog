package comment

import (
	"context"
	"time"

	"blog/internal/sys/db"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const collection = "comments"

func ListByPost(ctx context.Context, postID bson.ObjectID) ([]Comment, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}})
	cur, err := db.Collection(collection).Find(ctx, bson.D{{Key: "post_id", Value: postID}}, opts)
	if err != nil {
		return nil, err
	}

	var comments []Comment
	if err := cur.All(ctx, &comments); err != nil {
		return nil, err
	}
	return comments, nil
}

func Create(ctx context.Context, c *Comment) error {
	c.CreatedAt = time.Now()

	_, err := db.Collection(collection).InsertOne(ctx, c)
	return err
}
