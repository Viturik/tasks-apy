package main

import (
	"log"
	"net/http"
	httpmw "tasks-api/internal/http"
	"tasks-api/internal/storage/memory"

	"tasks-api/internal/handlers"
)

func main() {
	store := memory.New()
	h := handlers.New(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", h.TasksCollection)
	mux.HandleFunc("/tasks/", h.TaskItem)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte(`{"error":"method not allowed"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", httpmw.Logging(mux)); err != nil {
		log.Fatal(err)
	}
}
