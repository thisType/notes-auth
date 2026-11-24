package user

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserRepo struct {
	Col *mongo.Collection
}

func GetUserRepo(db *mongo.Database) *UserRepo {
	return &UserRepo{
		Col: db.Collection("users"),
	}
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	filter := bson.M{"email": email}
	var u User
	err := r.Col.FindOne(ctx, filter).Decode(&u)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return User{}, mongo.ErrNoDocuments
		}
		return User{}, fmt.Errorf("find my email failed:%w", err)
	}
	return u, nil
}

func (r *UserRepo) Create(ctx context.Context, u User) (User, error) {
	res, err := r.Col.InsertOne(ctx, u)

	if err != nil {
		return User{}, fmt.Errorf("Failed to add the user: %w", err)
	}
	id, ok := res.InsertedID.(bson.ObjectID)

	if !ok {
		return User{}, fmt.Errorf("Failed to insert the id")
	}

	u.ID = id
	return u, nil

}
