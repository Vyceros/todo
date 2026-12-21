package main

import (
	"errors"
	"testing"
)

func TestAdd(t *testing.T) {

	l := &List{}

	first := l.Add("Go to gym")
	second := l.Add("Shower after gym")

	if first.ID != 1 {
		t.Errorf("first.ID = %d, want 1", first.ID)
	}

	if second.ID != 2 {
		t.Errorf("second.ID = %d, want 2", second.ID)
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

			l := &List{}

			l.Add("one")
			l.Add("two")

			err := l.Remove(tt.id)

			if len(l.Tasks) != tt.wantLen {
				t.Fatalf("len = %d, want %d", len(l.Tasks), tt.wantLen)
			}
			if tt.wantErr {
				if !errors.Is(err, ErrorNotFound) {
					t.Fatalf("err = %v, want ErrorNotFound", err)
				}
			} else if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

		})

	}
}
