package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "policies.csv")
	command := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		args = append([]string{"-file", path}, args...)
		if err := run(args, &out); err != nil {
			t.Fatalf("run %v: %v", args, err)
		}
		return out.String()
	}

	command("seed")
	command("seed")
	objects := command("objects", "alice")
	if !strings.Contains(objects, "data1\n") || !strings.Contains(objects, "data2\n") {
		t.Fatalf("direct and inherited objects missing: %q", objects)
	}
	if got := command("add", "alice", "data3", "write"); got != "changed: true\n" {
		t.Fatalf("add: %q", got)
	}
	if got := command("add", "alice", "data3", "write"); got != "changed: false\n" {
		t.Fatalf("duplicate add: %q", got)
	}
	if got := command("list"); !strings.Contains(got, `p: ["alice" "data3" "write"]`) {
		t.Fatalf("added policy did not persist: %q", got)
	}
	if got := command("remove", "alice", "data3", "write"); got != "changed: true\n" {
		t.Fatalf("remove: %q", got)
	}
	if got := command("list"); strings.Contains(got, "data3") {
		t.Fatalf("removed policy was restored: %q", got)
	}
	if got := command("remove", "alice", "data3", "write"); got != "changed: false\n" {
		t.Fatalf("remove missing policy: %q", got)
	}
}

func TestPostgresPersistence(t *testing.T) {
	dsn := os.Getenv("CASBIN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set CASBIN_TEST_DATABASE_URL to test an existing PostgreSQL database")
	}
	t.Setenv("CASBIN_DATABASE_URL", dsn)
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		t.Fatal(err)
	}
	subject := fmt.Sprintf("casbin-example-test-%x", id)
	command := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		args = append([]string{"-backend", "postgres"}, args...)
		if err := run(args, &out); err != nil {
			t.Fatalf("run %v: %v", args, err)
		}
		return out.String()
	}
	t.Cleanup(func() {
		var out bytes.Buffer
		if err := run([]string{"-backend", "postgres", "remove", subject, "data", "read"}, &out); err != nil {
			t.Errorf("clean up test policy: %v", err)
		}
	})
	if got := command("add", subject, "data", "read"); got != "changed: true\n" {
		t.Fatalf("add: %q", got)
	}
	if got := command("list"); !strings.Contains(got, fmt.Sprintf(`p: [%q "data" "read"]`, subject)) {
		t.Fatalf("added policy did not persist: %q", got)
	}
	if got := command("remove", subject, "data", "read"); got != "changed: true\n" {
		t.Fatalf("remove: %q", got)
	}
	if got := command("list"); strings.Contains(got, subject) {
		t.Fatalf("removed policy was restored: %q", got)
	}
}

func TestInvalidCommandDoesNotCreateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "policies.csv")
	if err := run([]string{"-file", path, "add", "alice"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error for missing arguments")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no policy file, stat error: %v", err)
	}
}
