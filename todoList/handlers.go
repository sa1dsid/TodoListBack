package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprintln(w, "Привет")
	if err != nil {
		log.Println("Ошибка отправки ответа", err)
	}
}

func getTasksHandler(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	filterText := r.URL.Query().Get("only_uncompleted")

	filter := false
	if filterText != "" {
		var err error
		filter, err = strconv.ParseBool(filterText)
		if err != nil {
			http.Error(w, "Invalid filter", http.StatusBadRequest)
			return
		}
	}

	tasks, err := getTasksFromPostgres(r.Context(), pool, filter)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	sliceResponse := make([]*TaskResponse, 0)

	for _, task := range tasks {
		responseTask := TaskResponse{
			Id:          task.Id,
			Name:        task.Name,
			Description: task.Description,
			Completed:   task.completed,
			CreatedAt:   task.CreatedAt,
			CompletedAt: task.completedAt,
		}

		sliceResponse = append(sliceResponse, &responseTask)
	}

	data, err := json.Marshal(sliceResponse)
	if err != nil {
		fmt.Println("Ошибка преобразования", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		log.Println("err", err)
	}

}

func getTaskByIdHandler(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	idString := r.PathValue("id")

	id, err := strconv.Atoi(idString)
	if err != nil || id < 1 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	task, err := getTaskFromPostgres(r.Context(), pool, id)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			http.Error(w, ErrTaskNotFound.Error(), http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	taskResponse := TaskResponse{
		Id:          task.Id,
		Name:        task.Name,
		Description: task.Description,
		Completed:   task.completed,
		CreatedAt:   task.CreatedAt,
		CompletedAt: task.completedAt,
	}

	data, err := json.Marshal(taskResponse)
	if err != nil {
		fmt.Println("Ошибка преобразования", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		log.Println("err", err)
	}

}

func createTaskResponse(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {

	var taskRequest CreateTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&taskRequest); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	task, err := createTaskInPostgres(r.Context(), pool, taskRequest.Name, taskRequest.Description)
	if err != nil {
		if errors.Is(err, ErrInvalidTaskName) {
			http.Error(w, ErrInvalidTaskName.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	taskResponse := TaskResponse{
		Id:          task.Id,
		Name:        task.Name,
		Description: task.Description,
		Completed:   task.completed,
		CreatedAt:   task.CreatedAt,
		CompletedAt: task.completedAt,
	}

	data, err := json.Marshal(taskResponse)
	if err != nil {
		fmt.Println("Ошибка преобразования", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(data); err != nil {
		log.Println("err", err)
	}

}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	idString := r.PathValue("id")

	id, err := strconv.Atoi(idString)
	if err != nil || id < 1 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	if err := deleteTaskFromPostgres(r.Context(), pool, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			http.Error(w, ErrTaskNotFound.Error(), http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func changeStatus(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {

	idString := r.PathValue("id")
	var comleted CompletedRequest

	id, err := strconv.Atoi(idString)
	if err != nil || id < 1 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&comleted); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if comleted.Completed == nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if err := setTaskCompletedInPostgres(r.Context(), pool, id, *comleted.Completed); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			http.Error(w, ErrTaskNotFound.Error(), http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func changeTaskHandler(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {

	idString := r.PathValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil || id < 1 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	var newDataTask UpdataTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&newDataTask); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if newDataTask.Name == nil || newDataTask.Description == nil {
		http.Error(w, "Не передано одно из значений", http.StatusBadRequest)
		return
	}

	if err := updateTaskFromPostgres(r.Context(), pool, id, *newDataTask.Name, *newDataTask.Description); err != nil {
		switch {
		case errors.Is(err, ErrTaskNotFound):
			http.Error(w, ErrTaskNotFound.Error(), http.StatusNotFound)
		case errors.Is(err, ErrInvalidTaskName):
			http.Error(w, ErrInvalidTaskName.Error(), http.StatusBadRequest)
		default:
			log.Println("Ошибка обновления задачи", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
