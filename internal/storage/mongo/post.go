package mongo

import (
	"context"
	"time"

	"blog/internal/post"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PostRepo struct {
	col *mongo.Collection
}

func NewPostRepo(db *mongo.Database) *PostRepo {
	return &PostRepo{col: db.Collection("posts")}
}

func (r *PostRepo) List(ctx context.Context) ([]post.Post, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := r.col.Find(ctx, bson.D{{Key: "status", Value: post.StatusPublished}}, opts)
	if err != nil {
		return nil, err
	}

	var posts []post.Post
	if err := cur.All(ctx, &posts); err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *PostRepo) GetBySlug(ctx context.Context, slug string) (*post.Post, error) {
	var p post.Post
	err := r.col.FindOne(ctx, bson.D{{Key: "slug", Value: slug}}).Decode(&p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepo) GetByID(ctx context.Context, id bson.ObjectID) (*post.Post, error) {
	var p post.Post
	err := r.col.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepo) Create(ctx context.Context, p *post.Post) error {
	p.Status = post.StatusDraft
	p.CreatedAt = time.Now()
	p.UpdatedAt = p.CreatedAt

	_, err := r.col.InsertOne(ctx, p)
	return err
}

func (r *PostRepo) Publish(ctx context.Context, id bson.ObjectID) error {
	now := time.Now()
	_, err := r.col.UpdateByID(ctx, id, bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "status", Value: post.StatusPublished},
			{Key: "published_at", Value: now},
			{Key: "updated_at", Value: now},
		}},
	})
	return err
}

func (r *PostRepo) ListByAuthor(ctx context.Context, authorID bson.ObjectID) ([]post.Post, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := r.col.Find(ctx, bson.D{{Key: "author_id", Value: authorID}}, opts)
	if err != nil {
		return nil, err
	}

	var posts []post.Post
	if err := cur.All(ctx, &posts); err != nil {
		return nil, err
	}
	return posts, nil
}
