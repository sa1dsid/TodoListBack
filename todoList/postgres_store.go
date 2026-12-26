package main

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getTaskFromPostgres(ctx context.Context, pool *pgxpool.Pool, id int) (*Task, error) {
	var task Task

	row := pool.QueryRow(ctx, "SELECT id, name, description, completed, created_at, completed_at  FROM tasks WHERE id = $1", id)
	if err := row.Scan(&task.Id, &task.Name, &task.Description, &task.completed, &task.CreatedAt, &task.completedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return &task, nil
}

func getTasksFromPostgres(ctx context.Context, pool *pgxpool.Pool, onlyUncompleted bool) ([]*Task, error) {

	listTask := []*Task{}

	var query string

	query = `
    SELECT id, name, description, completed, created_at, completed_at
    FROM tasks
    `
	if onlyUncompleted {
		query += " WHERE completed = false"
	}
	query += " ORDER BY created_at DESC"

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.Id, &task.Name, &task.Description, &task.completed, &task.CreatedAt, &task.completedAt); err != nil {
			return nil, err
		}
		listTask = append(listTask, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return listTask, nil
}

func createTaskInPostgres(ctx context.Context, pool *pgxpool.Pool, name, description string) (*Task, error) {
	var task Task

	if strings.TrimSpace(name) == "" {
		return nil, ErrInvalidTaskName
	}

	query := `
    INSERT INTO tasks(name, description)
    VALUES($1, $2)
    RETURNING id, name, description, completed, created_at, completed_at
`

	row := pool.QueryRow(ctx, query, name, description)
	if err := row.Scan(&task.Id, &task.Name, &task.Description, &task.completed, &task.CreatedAt, &task.completedAt); err != nil {
		return nil, err
	}
	return &task, nil
}

func deleteTaskFromPostgres(ctx context.Context, pool *pgxpool.Pool, id int) error {

	var deleteId int

	query := `
    DELETE from tasks
    WHERE id = $1

    RETURNING id
`
	row := pool.QueryRow(ctx, query, id)
	if err := row.Scan(&deleteId); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTaskNotFound
		}
		log.Println(err)
		return err
	}
	return nil
}

func updateTaskFromPostgres(ctx context.Context, pool *pgxpool.Pool, id int, name, description string) error {

	var task Task

	if strings.TrimSpace(name) == "" {
		return ErrInvalidTaskName
	}

	query := `
    UPDATE tasks
    SET name = $1,
        description = $2
    WHERE id = $3
    RETURNING name, description
    `
	row := pool.QueryRow(ctx, query, name, description, id)
	if err := row.Scan(&task.Name, &task.Description); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTaskNotFound
		}
		return err
	}
	return nil
}

func setTaskCompletedInPostgres(ctx context.Context, pool *pgxpool.Pool, id int, completed bool) error {

	var completedId int

	query := `
    UPDATE tasks
    SET completed = $1,
    completed_at = CASE
        WHEN $1 THEN COALESCE(completed_at, CURRENT_TIMESTAMP)
        ELSE NULL
    END
    WHERE id = $2
    RETURNING id;
    `

	row := pool.QueryRow(ctx, query, completed, id)
	if err := row.Scan(&completedId); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTaskNotFound
		}
		return err
	}
	return nil

}
