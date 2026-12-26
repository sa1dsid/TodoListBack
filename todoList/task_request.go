package main

type CreateTaskRequest struct {
	Name        string
	Description string
}

type CompletedRequest struct {
	Completed *bool
}

type UpdataTaskRequest struct {
	Name        *string
	Description *string
}
