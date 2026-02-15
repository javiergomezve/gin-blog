package tag

import (
	"context"

	"blog/internal/sys/db"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const collection = "tags"

func List(ctx context.Context) ([]Tag, error) {
	cur, err := db.Collection(collection).Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}

	var tags []Tag
	if err := cur.All(ctx, &tags); err != nil {
		return nil, err
	}
	return tags, nil
}

func GetBySlug(ctx context.Context, slug string) (*Tag, error) {
	var t Tag
	err := db.Collection(collection).FindOne(ctx, bson.D{{Key: "slug", Value: slug}}).Decode(&t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func Create(ctx context.Context, t *Tag) error {
	_, err := db.Collection(collection).InsertOne(ctx, t)
	return err
}
