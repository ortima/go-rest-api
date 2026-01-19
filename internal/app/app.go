package app

import (
	"log"
	"net/http"
	"rest-api/internal/config"
	"rest-api/internal/database"
	"rest-api/internal/router"

	"github.com/joho/godotenv"
)

func Run() {
	_ = godotenv.Load()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	taskStore := database.NewTaskStore(db)

	r := router.NewRouter(taskStore)

	addr := ":" + cfg.ServerPort
	log.Printf("Server started on %s", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
