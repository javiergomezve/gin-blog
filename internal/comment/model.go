package comment

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Comment struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PostID    bson.ObjectID `bson:"post_id" json:"post_id"`
	AuthorID  bson.ObjectID `bson:"author_id" json:"author_id"`
	Content   string        `bson:"content" json:"content"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}
