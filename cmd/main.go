package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	db "github.com/AFIF-ZILANI/go-todo-cli/pkg"
)

const todoFile = "./todos.csv"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "add":
		err = runAdd(os.Args[2:])
	case "delete":
		err = runDelete(os.Args[2:])
	case "done":
		err = runDone(os.Args[2:])
	case "edit":
		err = runEdit(os.Args[2:])
	case "list":
		err = runList(os.Args[2:])
	default:
		fmt.Println("unknown subcommand:", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`usage:
  todo add "task text"
  todo list [-all]
  todo done <id> | done -all
  todo delete <id> | delete -all
  todo edit <id> "new task text"`)
}

func runAdd(args []string) error {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	addCmd.Parse(args)

	if len(addCmd.Args()) < 1 {
		return errors.New("add requires task text, e.g. todo add \"buy milk\"")
	}
	task := addCmd.Args()[0]

	nextId, err := db.GetNextTodoId(todoFile)
	if err != nil {
		return fmt.Errorf("getting next id: %w", err)
	}

	now := time.Now()
	todo := db.Todo{
		Id:        nextId,
		Task:      task,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := db.AddTodo(todoFile, todo); err != nil {
		return fmt.Errorf("adding todo: %w", err)
	}

	fmt.Printf("added #%d: %s\n", todo.Id, todo.Task)
	return nil
}

func runDelete(args []string) error {
	deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
	all := deleteCmd.Bool("all", false, "delete all tasks")
	deleteCmd.Parse(args)

	if *all {
		if err := db.DeleteAllTodos(todoFile); err != nil {
			return fmt.Errorf("deleting all todos: %w", err)
		}
		fmt.Println("deleted all todos")
		return nil
	}

	if len(deleteCmd.Args()) < 1 {
		return errors.New("delete requires an id, or use -all")
	}
	id, err := strconv.Atoi(deleteCmd.Args()[0])
	if err != nil {
		return fmt.Errorf("invalid id %q: %w", deleteCmd.Args()[0], err)
	}

	if err := db.DeleteTodoById(todoFile, id); err != nil {
		if errors.Is(err, db.ErrTodoNotFound) {
			return fmt.Errorf("no todo with id %d", id)
		}
		return fmt.Errorf("deleting todo: %w", err)
	}

	fmt.Printf("deleted #%d\n", id)
	return nil
}

func runDone(args []string) error {
	doneCmd := flag.NewFlagSet("done", flag.ExitOnError)
	all := doneCmd.Bool("all", false, "mark all tasks as done")
	doneCmd.Parse(args)

	if *all {
		if err := db.MarkAllTodosDone(todoFile); err != nil {
			return fmt.Errorf("marking all todos done: %w", err)
		}
		fmt.Println("marked all todos done")
		return nil
	}

	if len(doneCmd.Args()) < 1 {
		return errors.New("done requires an id, or use -all")
	}
	id, err := strconv.Atoi(doneCmd.Args()[0])
	if err != nil {
		return fmt.Errorf("invalid id %q: %w", doneCmd.Args()[0], err)
	}

	if err := db.MarkTodoDoneById(todoFile, id); err != nil {
		if errors.Is(err, db.ErrTodoNotFound) {
			return fmt.Errorf("no todo with id %d", id)
		}
		return fmt.Errorf("marking todo done: %w", err)
	}

	fmt.Printf("marked #%d done\n", id)
	return nil
}

func runEdit(args []string) error {
	editCmd := flag.NewFlagSet("edit", flag.ExitOnError)
	editCmd.Parse(args)

	if len(editCmd.Args()) < 2 {
		return errors.New(`edit requires an id and new text, e.g. todo edit 3 "new task text"`)
	}

	id, err := strconv.Atoi(editCmd.Args()[0])
	if err != nil {
		return fmt.Errorf("invalid id %q: %w", editCmd.Args()[0], err)
	}
	newTask := editCmd.Args()[1]

	existing, err := db.ReadTodoById(todoFile, id)
	if err != nil {
		if errors.Is(err, db.ErrTodoNotFound) {
			return fmt.Errorf("no todo with id %d", id)
		}
		return fmt.Errorf("reading todo: %w", err)
	}

	existing.Task = newTask
	existing.UpdatedAt = time.Now()

	if err := db.UpdateTodo(todoFile, existing); err != nil {
		return fmt.Errorf("updating todo: %w", err)
	}

	fmt.Printf("updated #%d: %s\n", id, newTask)
	return nil
}

func runList(args []string) error {
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)
	all := listCmd.Bool("all", false, "show completed too")
	listCmd.Parse(args)

	todos, err := db.ReadAllTodos(todoFile)
	if err != nil {
		return fmt.Errorf("reading todos: %w", err)
	}

	if len(todos) == 0 {
		fmt.Println("no todos yet")
		return nil
	}

	shown := 0
	for _, t := range todos {
		if t.Done && !*all {
			continue
		}
		status := " "
		if t.Done {
			status = "x"
		}
		fmt.Printf("[%s] #%d  %s\n", status, t.Id, t.Task)
		shown++
	}

	if shown == 0 {
		fmt.Println("no pending todos (use -all to see completed)")
	}

	return nil
}
