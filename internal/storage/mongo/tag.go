package mongo

import (
	"context"

	"blog/internal/tag"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TagRepo struct {
	col *mongo.Collection
}

func NewTagRepo(db *mongo.Database) *TagRepo {
	return &TagRepo{col: db.Collection("tags")}
}

func (r *TagRepo) List(ctx context.Context) ([]tag.Tag, error) {
	cur, err := r.col.Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}

	var tags []tag.Tag
	if err := cur.All(ctx, &tags); err != nil {
		return nil, err
	}
	return tags, nil
}

func (r *TagRepo) GetBySlug(ctx context.Context, slug string) (*tag.Tag, error) {
	var t tag.Tag
	err := r.col.FindOne(ctx, bson.D{{Key: "slug", Value: slug}}).Decode(&t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TagRepo) Create(ctx context.Context, t *tag.Tag) error {
	_, err := r.col.InsertOne(ctx, t)
	return err
}
