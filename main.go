package main

import (
	"fmt"
	"os"
	"strconv"
)

const dataFile = "tasks.json"

func main() {

	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	l, err := Load(dataFile)

	if err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	switch os.Args[1] {

	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo add <title>")
			os.Exit(1)
		}

		task := l.Add(os.Args[2])
		if err := Save(dataFile, l); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Printf("added task %d: %s\n", task.ID, task.Title)

	case "list":
		if len(l.Tasks) == 0 {
			fmt.Println("no tasks")
			break
		}

		for _, t := range l.Tasks {
			mark := " "
			if t.Done == true {
				mark = "x"
			}
			fmt.Printf("%d [%s] %s\n", t.ID, mark, t.Title)
		}
	case "done":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo done <id>")
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])

		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid id %q\n", os.Args[2])
			os.Exit(1)
		}

		if err := l.Complete(id); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s", err)
			os.Exit(1)
		}

		if err := Save(dataFile, l); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s", err)
			os.Exit(1)
		}
		fmt.Printf("completed task %d\n", id)

	case "rm":
		if len(os.Args) < 3 {

			fmt.Fprintln(os.Stderr, "usage: todo rm <id>")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])

		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid id %q\n", os.Args[2])
			os.Exit(1)
		}

		if err := l.Remove(id); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s", err)
			os.Exit(1)
		}

		if err := Save(dataFile, l); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s", err)
			os.Exit(1)
		}

		fmt.Printf("Removed task %d\n", id)

	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: todo <add|list|done|rm> [args]")
}
