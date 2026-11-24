package app

import (
	"context"
	"fmt"
	"notes-auth/internal/config"
	"notes-auth/internal/database"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type App struct {
	Config config.Config
	Client *mongo.Client
	DB     *mongo.Database
}

func (a *App) Close(ctx context.Context) error {
	if a.Client == nil {
		return nil
	}
	closeCtx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	if err := a.Client.Disconnect(closeCtx); err != nil {
		return fmt.Errorf("Failed to disconnect: %w", err)
	}
	return nil
}

func GetApp(ctx context.Context) (*App, error) {

	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	mong, err := database.GetConnection(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &App{
		Config: cfg, Client: mong.Client, DB: mong.DB,
	}, nil

}
