package internal

import (
	"log"
	"net/http"
	"rest-api/internal/app"
	"rest-api/internal/config"
	"rest-api/internal/router"

	"github.com/joho/godotenv"
)

func Run() {
	_ = godotenv.Load()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	application, err := app.NewApp(cfg.DatabaseUrl, cfg)
	if err != nil {
		log.Fatal(err)
	}

	r := router.NewRouter(application)

	addr := ":" + cfg.ServerPort
	log.Printf("Server started on %s", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
