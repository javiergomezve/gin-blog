package user

import (
	"context"
	"time"

	"blog/internal/sys/db"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

const collection = "users"

func List(ctx context.Context) ([]User, error) {
	cur, err := db.Collection(collection).Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}

	var users []User
	if err := cur.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func GetByID(ctx context.Context, id bson.ObjectID) (*User, error) {
	var u User
	err := db.Collection(collection).FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&u)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := db.Collection(collection).FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&u)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func Create(ctx context.Context, u *User, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u.PasswordHash = string(hash)
	u.CreatedAt = time.Now()
	u.UpdatedAt = u.CreatedAt

	_, err = db.Collection(collection).InsertOne(ctx, u)
	return err
}
