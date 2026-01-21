package app

import (
	"rest-api/internal/config"
	"rest-api/internal/database"
)

type App struct {
	Stores    *database.Stores
	JWTSecret []byte
}

func NewApp(dbURL string, cfg *config.Config) (*App, error) {
	db, err := database.Connect(dbURL)
	if err != nil {
		return nil, err
	}

	stores := database.NewStores(db)

	return &App{
		Stores:    stores,
		JWTSecret: []byte(cfg.JWTSecret),
	}, nil
}
