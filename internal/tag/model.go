package tag

import "go.mongodb.org/mongo-driver/v2/bson"

type Tag struct {
	ID   bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name string        `bson:"name" json:"name"`
	Slug string        `bson:"slug" json:"slug"`
}
