package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sirgreyk/sandbox-gamma/todo/internal/store"
)

const usage = `usage:
  todo add <title>
  todo done <id>
  todo ls`

func main() {
	if len(os.Args) < 2 {
		fmt.Println(usage)
		os.Exit(2)
	}

	s, err := store.Open("todo.json")
	check(err)

	switch os.Args[1] {
	case "add":
		it := s.Add(strings.Join(os.Args[2:], " "))
		fmt.Printf("added #%d\n", it.ID)
	case "done":
		id, err := strconv.Atoi(os.Args[2])
		check(err)
		check(s.Complete(id))
	case "ls":
		for _, it := range s.Items {
			mark := " "
			if it.Done {
				mark = "x"
			}
			fmt.Printf("[%s] %3d  %s\n", mark, it.ID, it.Title)
		}
		return
	default:
		fmt.Println(usage)
		os.Exit(2)
	}
	check(s.Save())
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
