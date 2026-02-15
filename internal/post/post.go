package post

import (
	"context"
	"time"

	"blog/internal/sys/db"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const collection = "posts"

func List(ctx context.Context) ([]Post, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := db.Collection(collection).Find(ctx, bson.D{{Key: "status", Value: StatusPublished}}, opts)
	if err != nil {
		return nil, err
	}

	var posts []Post
	if err := cur.All(ctx, &posts); err != nil {
		return nil, err
	}
	return posts, nil
}

func GetBySlug(ctx context.Context, slug string) (*Post, error) {
	var p Post
	err := db.Collection(collection).FindOne(ctx, bson.D{{Key: "slug", Value: slug}}).Decode(&p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func GetByID(ctx context.Context, id bson.ObjectID) (*Post, error) {
	var p Post
	err := db.Collection(collection).FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func Create(ctx context.Context, p *Post) error {
	p.Status = StatusDraft
	p.CreatedAt = time.Now()
	p.UpdatedAt = p.CreatedAt

	_, err := db.Collection(collection).InsertOne(ctx, p)
	return err
}

func Publish(ctx context.Context, id bson.ObjectID) error {
	now := time.Now()
	_, err := db.Collection(collection).UpdateByID(ctx, id, bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "status", Value: StatusPublished},
			{Key: "published_at", Value: now},
			{Key: "updated_at", Value: now},
		}},
	})
	return err
}

func ListByAuthor(ctx context.Context, authorID bson.ObjectID) ([]Post, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := db.Collection(collection).Find(ctx, bson.D{{Key: "author_id", Value: authorID}}, opts)
	if err != nil {
		return nil, err
	}

	var posts []Post
	if err := cur.All(ctx, &posts); err != nil {
		return nil, err
	}
	return posts, nil
}
