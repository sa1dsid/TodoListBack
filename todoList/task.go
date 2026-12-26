package main

import (
	"fmt"
	"time"
)

type Task struct {
	Id          int
	Name        string
	Description string
	completed   bool
	CreatedAt   time.Time
	completedAt *time.Time
}

func (t *Task) Println() {
	fmt.Println("Task ID: ", t.Id)
	fmt.Println("Task Name: ", t.Name)
	fmt.Println("Task Description: ", t.Description)
	fmt.Println("Task Completed: ", t.completed)
	fmt.Println("Task Created At: ", t.CreatedAt)

	if t.completedAt != nil {
		fmt.Println("Task Completed At: ", *t.completedAt)
	} else {
		fmt.Println("Task Completed At: nil")
	}
}

func (t *Task) SetCompleted(completed bool) {
	if t.completed == completed {
		return
	}
	t.completed = completed

	if completed {
		timeNow := time.Now()
		t.completedAt = &timeNow
	} else {
		t.completedAt = nil
	}
}
