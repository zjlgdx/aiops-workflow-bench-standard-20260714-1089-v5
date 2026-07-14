package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

const activeStatus = "active"

var (
	errEmptyTitle = errors.New("title must not be empty")
	errUsage      = errors.New("usage: todo <add|list|done>")
)

type todo struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
	Title  string `json:"title"`
}

type database struct {
	NextID int    `json:"next_id"`
	Todos  []todo `json:"todos"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, errUsage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "version" {
		fmt.Println("todo-bench seed")
		return nil
	}

	path := os.Getenv("TODO_DB")
	switch {
	case len(args) == 2 && args[0] == "add":
		return add(path, args[1])
	case len(args) == 1 && args[0] == "list":
		return list(path)
	default:
		return errUsage
	}
}

func add(path, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errEmptyTitle
	}

	state, err := load(path)
	if err != nil {
		return err
	}
	id := state.NextID
	state.NextID++
	state.Todos = append(state.Todos, todo{ID: id, Status: activeStatus, Title: title})
	if err := save(path, state); err != nil {
		return err
	}

	fmt.Printf("added %d\n", id)
	return nil
}

func list(path string) error {
	state, err := load(path)
	if err != nil {
		return err
	}
	sort.Slice(state.Todos, func(i, j int) bool {
		return state.Todos[i].ID < state.Todos[j].ID
	})
	for _, item := range state.Todos {
		fmt.Printf("%d\t%s\t%s\n", item.ID, item.Status, item.Title)
	}
	return nil
}

func load(path string) (database, error) {
	state := database{NextID: 1}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return database{}, fmt.Errorf("read database: %w", err)
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return database{}, fmt.Errorf("decode database: %w", err)
	}
	if state.NextID < 1 {
		state.NextID = 1
	}
	return state, nil
}

func save(path string, state database) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode database: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write database: %w", err)
	}
	return nil
}
