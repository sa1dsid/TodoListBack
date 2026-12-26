package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	ctx := context.Background()
	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		fmt.Println("DATABASE_URL не задана")
		return
	}
	pool, poolErr := pgxpool.New(ctx, databaseUrl)
	if poolErr != nil {
		fmt.Println(poolErr, "Ошибка")
		return
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		fmt.Println("Ошибка", err)
		return
	}
	fmt.Println("PostgreSQL подключен")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		getTasksHandler(w, r, pool)
	})
	mux.HandleFunc("GET /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		getTaskByIdHandler(w, r, pool)
	})
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		createTaskResponse(w, r, pool)
	})
	mux.HandleFunc("DELETE /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		deleteTaskHandler(w, r, pool)
	})
	mux.HandleFunc("PATCH /tasks/{id}/completion", func(w http.ResponseWriter, r *http.Request) {
		changeStatus(w, r, pool)
	})
	mux.HandleFunc("PATCH /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		changeTaskHandler(w, r, pool)
	})

	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("err", err.Error())
		return
	}

}
