package main

import (
	"errors"
	"testing"
)

func newTestList(t *testing.T) *List {

	t.Helper()
	l := &List{}
	l.Add("one")
	l.Add("two")

	return l
}

func TestAdd(t *testing.T) {

	l := &List{}

	first := l.Add("Go to gym")
	second := l.Add("Shower after gym")

	if first.ID != 1 {
		t.Fatalf("first.ID = %d, want 1", first.ID)
	}

	if second.ID != 2 {
		t.Fatalf("second.ID = %d, want 2", second.ID)
	}

	if len(l.Tasks) != 2 {
		t.Fatalf("len(Tasks) = %d, want 2", len(l.Tasks))
	}

}

func TestRemove(t *testing.T) {

	tests := []struct {
		name    string
		id      int
		wantErr bool
		wantLen int
	}{
		{"existing task", 1, false, 1},
		{"missing task", 99, true, 2},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			l := newTestList(t)

			err := l.Remove(tt.id)

			if tt.wantErr {
				if !errors.Is(err, ErrorNotFound) {
					t.Fatalf("err = %v, want ErrorNotFound", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(l.Tasks) != tt.wantLen {
				t.Fatalf("len = %d, want %d", len(l.Tasks), tt.wantLen)
			}

			if !tt.wantErr {

				for _, task := range l.Tasks {
					if task.ID == tt.id {
						t.Errorf("task %d removed but still present", tt.id)
					}
				}
			}

		})

	}
}

func TestComplete(t *testing.T) {

	tests := []struct {
		name    string
		id      int
		wantErr bool
	}{
		{"this task exists", 1, false},
		{"this task doesn't exist", 99, true},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			l := newTestList(t)

			err := l.Complete(tt.id)

			if tt.wantErr {
				if !errors.Is(err, ErrorNotFound) {
					t.Fatalf("err = %v want ErrorNotFound", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			for _, tasks := range l.Tasks {
				wantDone := !tt.wantErr && tasks.ID == tt.id
				if tasks.Done != wantDone {
					t.Fatalf("task %d: Done = %v, want %v", tasks.ID, tasks.Done, wantDone)
				}

			}
		})
	}

}
