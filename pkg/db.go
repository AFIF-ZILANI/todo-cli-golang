package db

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// ErrTodoNotFound is returned when a lookup by id finds nothing.
var ErrTodoNotFound = errors.New("todo not found")

var csvHeader = []string{"id", "task", "done", "created_at", "updated_at"}

type Todo struct {
	Id        int
	Task      string
	Done      bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ToRecord converts a Todo into a CSV row. Single source of truth for
// the encoding — every write path uses this instead of hand-building
// the []string itself.
func (t Todo) ToRecord() []string {
	return []string{
		strconv.Itoa(t.Id),
		t.Task,
		strconv.FormatBool(t.Done),
		t.CreatedAt.Format(time.RFC3339),
		t.UpdatedAt.Format(time.RFC3339),
	}
}

// todoFromRecord parses a CSV row back into a Todo. Mirror of ToRecord.
func todoFromRecord(record []string) (Todo, error) {
	if len(record) != 5 {
		return Todo{}, fmt.Errorf("malformed record: expected 5 fields, got %d", len(record))
	}

	id, err := strconv.Atoi(record[0])
	if err != nil {
		return Todo{}, fmt.Errorf("parsing id: %w", err)
	}
	done, err := strconv.ParseBool(record[2])
	if err != nil {
		return Todo{}, fmt.Errorf("parsing done: %w", err)
	}
	createdAt, err := time.Parse(time.RFC3339, record[3])
	if err != nil {
		return Todo{}, fmt.Errorf("parsing created_at: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339, record[4])
	if err != nil {
		return Todo{}, fmt.Errorf("parsing updated_at: %w", err)
	}

	return Todo{
		Id:        id,
		Task:      record[1],
		Done:      done,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

// writeAll atomically overwrites filename with the header + given todos.
// It writes to a temp file in the same directory first, then renames it
// over the target — so a crash mid-write can't leave a truncated file.
func writeAll(filename string, todos []Todo) (err error) {
	dir := filepath.Dir(filename)
	tmp, err := os.CreateTemp(dir, "todo-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpName := tmp.Name()

	// Ensure the temp file is cleaned up if we exit before a successful
	// rename (e.g. a write error partway through).
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmpName)
		}
	}()

	writer := csv.NewWriter(tmp)

	if err = writer.Write(csvHeader); err != nil {
		return fmt.Errorf("writing header: %w", err)
	}
	for _, t := range todos {
		if err = writer.Write(t.ToRecord()); err != nil {
			return fmt.Errorf("writing record id=%d: %w", t.Id, err)
		}
	}

	writer.Flush()
	if err = writer.Error(); err != nil {
		return fmt.Errorf("flushing csv writer: %w", err)
	}

	if err = tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	if err = os.Rename(tmpName, filename); err != nil {
		return fmt.Errorf("renaming temp file into place: %w", err)
	}

	return nil
}

// InitCSV creates a fresh CSV file containing only the header.
func InitCSV(filename string) error {
	return writeAll(filename, nil)
}

// ReadAllTodos reads and parses every todo in the file.
func ReadAllTodos(filename string) ([]Todo, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", filename, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("reading csv: %w", err)
	}

	if len(records) == 0 {
		return []Todo{}, nil
	}

	todos := make([]Todo, 0, len(records)-1)
	for _, record := range records[1:] { // skip header
		t, err := todoFromRecord(record)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}

	return todos, nil
}

// AddTodo appends a new todo. Note: this still requires a read of the
// whole file to assign a safe next id — see GetNextTodoId.
func AddTodo(filename string, todo Todo) error {
	todos, err := ReadAllTodos(filename)
	if err != nil {
		return err
	}
	todos = append(todos, todo)
	return writeAll(filename, todos)
}

// UpdateTodo replaces the todo with matching Id. Returns ErrTodoNotFound
// if no such id exists — callers should check for that explicitly.
func UpdateTodo(filename string, updated Todo) error {
	todos, err := ReadAllTodos(filename)
	if err != nil {
		return err
	}

	found := false
	for i, t := range todos {
		if t.Id == updated.Id {
			todos[i] = updated
			found = true
			break
		}
	}
	if !found {
		return ErrTodoNotFound
	}

	return writeAll(filename, todos)
}

// DeleteTodoById removes the todo with the given id.
func DeleteTodoById(filename string, id int) error {
	todos, err := ReadAllTodos(filename)
	if err != nil {
		return err
	}

	kept := todos[:0:0] // fresh slice, don't mutate the one we just read into
	found := false
	for _, t := range todos {
		if t.Id == id {
			found = true
			continue
		}
		kept = append(kept, t)
	}
	if !found {
		return ErrTodoNotFound
	}

	return writeAll(filename, kept)
}

// DeleteAllTodos wipes every todo, keeping the header.
func DeleteAllTodos(filename string) error {
	return InitCSV(filename)
}

// ReadTodoById returns the todo with the given id, or ErrTodoNotFound.
func ReadTodoById(filename string, id int) (Todo, error) {
	todos, err := ReadAllTodos(filename)
	if err != nil {
		return Todo{}, err
	}
	for _, t := range todos {
		if t.Id == id {
			return t, nil
		}
	}
	return Todo{}, ErrTodoNotFound
}

// MarkAllTodosDone marks every todo as done.
func MarkAllTodosDone(filename string) error {
	todos, err := ReadAllTodos(filename)
	if err != nil {
		return err
	}

	now := time.Now()
	for i := range todos {
		todos[i].Done = true
		todos[i].UpdatedAt = now
	}

	return writeAll(filename, todos)
}

// MarkTodoDoneById marks a single todo done by id.
func MarkTodoDoneById(filename string, id int) error {
	todos, err := ReadAllTodos(filename)
	if err != nil {
		return err
	}

	found := false
	now := time.Now()
	for i := range todos {
		if todos[i].Id == id {
			todos[i].Done = true
			todos[i].UpdatedAt = now
			found = true
			break
		}
	}
	if !found {
		return ErrTodoNotFound
	}

	return writeAll(filename, todos)
}

// GetNextTodoId returns max(existing ids) + 1.
//
// Known limitation: this is a read-then-compute with no locking, so it
// is NOT safe under concurrent callers — two goroutines calling this
// at once could compute the same id. Fine for a single-user sequential
// CLI. Not fine if you ever add concurrent access (a future project,
// not this one).
func GetNextTodoId(filename string) (int, error) {
	todos, err := ReadAllTodos(filename)
	if err != nil {
		return 0, err
	}

	maxId := 0
	for _, t := range todos {
		if t.Id > maxId {
			maxId = t.Id
		}
	}
	return maxId + 1, nil
}
