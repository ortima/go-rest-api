package main

import (
	"log"
	"net/http"
	"rest-api/internal/config"
	"rest-api/internal/database"
	"rest-api/internal/handlers"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using OS envs")
	}

	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Starting server... %s", cfg.ServerPort)

	db, err := database.Connect(cfg.DatabaseUrl)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("Успешно подключено к БД")

	taskStore := database.NewTaskStore(db)
	handler := handlers.NewHandlers(taskStore)

	mux := http.NewServeMux()

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/tasks", methodHandler(handler.GetAllTasks, http.MethodGet))
	apiMux.HandleFunc("/tasks/create", methodHandler(handler.CreateTask, http.MethodPost))
	apiMux.HandleFunc("/tasks/", taskIDHandler(handler))

	mux.Handle("/api/", http.StripPrefix("/api", apiMux))
	loggedMux := loggingMiddleWare(mux)

	serverAddr := ":" + cfg.ServerPort

	err = http.ListenAndServe(serverAddr, loggedMux)

	if err != nil {
		log.Fatal(err)
	}
}

func methodHandler(handlerFunc http.HandlerFunc, allowedMethod string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != allowedMethod {
			http.Error(
				w,
				http.StatusText(http.StatusMethodNotAllowed),
				http.StatusMethodNotAllowed,
			)
			return
		}

		handlerFunc(w, r)
	}
}

func taskIDHandler(handler *handlers.Handlers) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {

		case http.MethodGet:
			handler.GetTaskById(w, r)

		case http.MethodPut:
			handler.UpdateTask(w, r)

		case http.MethodDelete:
			handler.DeleteTask(w, r)

		default:
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}

	}
}

func loggingMiddleWare(h http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		h.ServeHTTP(w, r)
	}
}
