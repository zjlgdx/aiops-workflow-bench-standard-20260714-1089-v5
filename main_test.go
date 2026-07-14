package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAddPersistsTrimmedTodosAndListPrintsThemInIDOrder(t *testing.T) {
	binary := buildTodo(t)
	database := filepath.Join(t.TempDir(), "todos.json")

	stdout, stderr, err := runTodo(binary, database, "add", "  Buy milk  ")
	if err != nil {
		t.Fatalf("first add failed: %v\nstderr: %s", err, stderr)
	}
	if stdout != "added 1\n" {
		t.Fatalf("first add stdout = %q, want %q", stdout, "added 1\n")
	}

	stdout, stderr, err = runTodo(binary, database, "add", "Walk dog")
	if err != nil {
		t.Fatalf("second add failed: %v\nstderr: %s", err, stderr)
	}
	if stdout != "added 2\n" {
		t.Fatalf("second add stdout = %q, want %q", stdout, "added 2\n")
	}

	stdout, stderr, err = runTodo(binary, database, "list")
	if err != nil {
		t.Fatalf("list failed: %v\nstderr: %s", err, stderr)
	}
	want := "1\tactive\tBuy milk\n2\tactive\tWalk dog\n"
	if stdout != want {
		t.Fatalf("list stdout = %q, want %q", stdout, want)
	}
}

func TestAddRejectsEmptyTitleWithoutModifyingDatabase(t *testing.T) {
	binary := buildTodo(t)
	database := filepath.Join(t.TempDir(), "todos.json")

	_, stderr, err := runTodo(binary, database, "add", "existing")
	if err != nil {
		t.Fatalf("seed add failed: %v\nstderr: %s", err, stderr)
	}
	before, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database before invalid add: %v", err)
	}

	stdout, stderr, err := runTodo(binary, database, "add", " \t\n ")
	if err == nil {
		t.Fatal("empty title succeeded, want non-zero exit")
	}
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		t.Fatalf("empty title error = %T %v, want process exit error", err, err)
	}
	if stdout != "" {
		t.Fatalf("empty title stdout = %q, want empty", stdout)
	}
	if stderr != "title must not be empty\n" {
		t.Fatalf("empty title stderr = %q, want %q", stderr, "title must not be empty\n")
	}
	after, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database after invalid add: %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("database changed after invalid add\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestInvalidCommandPreservesUsageExitStatus(t *testing.T) {
	binary := buildTodo(t)

	stdout, stderr, err := runTodo(binary, filepath.Join(t.TempDir(), "todos.json"), "unknown")
	if err == nil {
		t.Fatal("invalid command succeeded, want non-zero exit")
	}
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		t.Fatalf("invalid command error = %T %v, want process exit error", err, err)
	}
	if exitError.ExitCode() != 2 {
		t.Fatalf("invalid command exit status = %d, want 2", exitError.ExitCode())
	}
	if stdout != "" {
		t.Fatalf("invalid command stdout = %q, want empty", stdout)
	}
	if stderr != "usage: todo <add|list|done>\n" {
		t.Fatalf("invalid command stderr = %q, want usage", stderr)
	}
}

func buildTodo(t *testing.T) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "todo")
	command := exec.Command("go", "build", "-o", binary, ".")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build todo: %v\n%s", err, output)
	}
	return binary
}

func runTodo(binary, database string, args ...string) (string, string, error) {
	command := exec.Command(binary, args...)
	command.Env = append(os.Environ(), "TODO_DB="+database)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	return stdout.String(), stderr.String(), err
}
