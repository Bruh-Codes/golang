package app

import (
	"context"
	"fmt"
	"go-auth/internal/db"
	"go-auth/internal/httpserver/config"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type App struct {
	Config      config.Config
	MongoClient *mongo.Client
	DB          *mongo.Database
}

func New(ctx context.Context) (*App, error) {

	//load env
	cfg, err := config.Load()

	if err != nil {
		return nil, err
	}

	//db connection
	mongoCli, err := db.Connect(ctx, cfg)

	if err != nil {
		return nil, err
	}

	//return struct data

	return &App{
		Config:      cfg,
		MongoClient: mongoCli.Client,
		DB:          mongoCli.DB,
	}, nil

}

func (a *App) Close(ctx context.Context) error {

	//utilize struct data
	if a.MongoClient == nil {
		return nil
	}
	closeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	if err := a.MongoClient.Disconnect(closeCtx); err != nil {

		return fmt.Errorf("mongo disconnect failed: %w", err)

	}
	return nil
}
