package main

import "time"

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
	// TODO: build a Task, append it, bump NextID, return it
}

func (l *List) Complete(id int) error {
	// TODO: find the task, mark it done, return an error if not found
}
