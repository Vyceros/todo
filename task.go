package main

import (
	"fmt"
	"slices"
	"time"
)

type Task struct {
	ID      int       `json:"id"`
	Title   string    `json:"title"`
	Done    bool      `json:"done"`
	Created time.Time `json:"created"`
}

type List struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

func (l *List) Add(title string) Task {
	l.NextID++
	task := Task{
		ID:      l.NextID,
		Title:   title,
		Created: time.Now(),
	}

	l.Tasks = append(l.Tasks, task)
	return task
}

func (l *List) Complete(id int) error {
	// TODO: find the task, mark it done, return an error if not found

	for i := range l.Tasks {
		if l.Tasks[i].ID == id {

			l.Tasks[i].Done = true

			return nil
		}
	}
	return fmt.Errorf("Task id %d is not found", id)
}

func (l *List) Remove(id int) error {
	//TODO: Find the task, remove it, return error if not found

	for i := range l.Tasks {
		if l.Tasks[i].ID == id {
			l.Tasks = slices.Delete(l.Tasks, i, i+1)

			return nil
		}
	}
	return fmt.Errorf("Task id %d is not found", id)
}
