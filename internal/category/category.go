package category

import (
	"context"

	"blog/internal/sys/db"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const collection = "categories"

func List(ctx context.Context) ([]Category, error) {
	cur, err := db.Collection(collection).Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}

	var categories []Category
	if err := cur.All(ctx, &categories); err != nil {
		return nil, err
	}
	return categories, nil
}

func GetBySlug(ctx context.Context, slug string) (*Category, error) {
	var c Category
	err := db.Collection(collection).FindOne(ctx, bson.D{{Key: "slug", Value: slug}}).Decode(&c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func Create(ctx context.Context, c *Category) error {
	_, err := db.Collection(collection).InsertOne(ctx, c)
	return err
}
