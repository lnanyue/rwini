package main

import (
	"os"
	"testing"
)

// createTempIni creates a temporary INI file with the given content and returns its path.
// It uses os.CreateTemp to align with Go 1.21+ conventions.
func createTempIni(t testing.TB, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "test-*.ini")
	if err != nil {
		t.Fatalf("failed to create temp ini: %v", err)
	}
	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatalf("failed to write temp ini: %v", err)
	}
	f.Close()
	return f.Name()
}
