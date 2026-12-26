package main

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
)

type TaskStore struct {
	taskList map[int]*Task
	lastId   int
	mtx      sync.Mutex
}

func (ts *TaskStore) AddNewTask(name string, description string) (*Task, error) {
	ts.mtx.Lock()
	defer ts.mtx.Unlock()
    
	ts.lastId++
	newTask := Task{
		Id:          ts.lastId,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
	}

	ts.taskList[newTask.Id] = &newTask
	newTaskClone := ts.cloneTask(&newTask)
	return newTaskClone, nil

}

// true - только невыполненные, false - все
func (ts *TaskStore) GetTasks(onlyUncompleted bool) []*Task {
	ts.mtx.Lock()
	defer ts.mtx.Unlock()

	tasksList := make([]*Task, 0)

	for _, task := range ts.taskList {
		if onlyUncompleted && task.completed {
			continue
		}
		tasksList = append(tasksList, ts.cloneTask(task))
	}

	slices.SortFunc(tasksList, func(a, b *Task) int {
		if a.CreatedAt.After(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.Before(b.CreatedAt) {
			return 1
		}
		return 0
	})

	return tasksList
}

// поиск по id
func (ts *TaskStore) GetTaskById(idTask int) (*Task, error) {
	ts.mtx.Lock()
	defer ts.mtx.Unlock()

	task, ok := ts.taskList[idTask]
	if !ok {
		return nil, errors.New("task not found")
	}

	taskClone := ts.cloneTask(task)
	return taskClone, nil

}

// удаление по id
func (ts *TaskStore) DeleteTaskById(idTask int) error {
	ts.mtx.Lock()
	defer ts.mtx.Unlock()

	_, ok := ts.taskList[idTask]
	if !ok {
		return errors.New("task not found")
	}
	delete(ts.taskList, idTask)
	return nil
}

func (ts *TaskStore) SetTaskCompleted(id int, isCompleted bool) error {
	ts.mtx.Lock()
	defer ts.mtx.Unlock()

	task, ok := ts.taskList[id]
	if !ok {
		return errors.New("task not found")
	}

	task.SetCompleted(isCompleted)
	return nil

}

func (ts *TaskStore) cloneTask(task *Task) *Task {
	var completedAtCopy time.Time
	copyTask := *task

	if task.completedAt != nil {
		completedAtCopy = *task.completedAt
		copyTask.completedAt = &completedAtCopy
	}

	return &copyTask

}

func (ts *TaskStore) UpdateTask(id int, name, description string) error {
	ts.mtx.Lock()
	defer ts.mtx.Unlock()

	_, ok := ts.taskList[id]
	if !ok {
		return ErrTaskNotFound
	}

	if strings.TrimSpace(name) == "" {
		return ErrInvalidTaskName
	}

	ts.taskList[id].Name = name
	ts.taskList[id].Description = description
	return nil
}
