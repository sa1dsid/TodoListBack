package main

import "errors"

var (
	ErrTaskNotFound    = errors.New("Task not found")
	ErrInvalidTaskName = errors.New("Invalid task name")
)
