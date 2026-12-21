package main

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

var ErrorNotFound = errors.New("Task not found")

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

	for i := range l.Tasks {
		if l.Tasks[i].ID == id {

			l.Tasks[i].Done = true

			return nil
		}
	}
	return fmt.Errorf("Task id %d: %w", id, ErrorNotFound)
}

func (l *List) Remove(id int) error {

	for i := range l.Tasks {
		if l.Tasks[i].ID == id {
			l.Tasks = slices.Delete(l.Tasks, i, i+1)

			return nil
		}
	}
	return fmt.Errorf("Task id %d: %w", id, ErrorNotFound)
}
