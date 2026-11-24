package database

import (
	"context"
	"fmt"
	"notes-auth/internal/config"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type Mongo struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func GetConnection(ctx context.Context, conf config.Config) (*Mongo, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	clientOption := options.Client().ApplyURI(conf.MongoUri).SetServerAPIOptions(serverAPI)
	client, err := mongo.Connect(clientOption)

	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongodb:")
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping mongodb:")
	}

	database := client.Database(conf.MongoDb)

	return &Mongo{Client: client, DB: database}, nil

}

func CloseConnection(client *mongo.Client, database *mongo.Database) error {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return client.Disconnect(ctx)
}
