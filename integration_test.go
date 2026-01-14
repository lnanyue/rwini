package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCLIReadOperation tests the CLI read operation
func TestCLIReadOperation(t *testing.T) {
	// Create a temporary INI file
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	content := "[Database]\nhost = localhost\nport = 5432\n"
	if _, err := tmpFile.Write([]byte(content)); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	tmpFile.Close()

	// Parse and read
	file, _ := os.Open(tmpFile.Name())
	defer file.Close()

	ini, _ := ParseIni(file)
	host, ok := ini.Get("Database", "host")

	if !ok || host != "localhost" {
		t.Fatalf("CLI read failed: expected 'localhost', got '%s'", host)
	}
}

// TestCLIWriteOperation tests the CLI write operation
func TestCLIWriteOperation(t *testing.T) {
	// Create a temporary INI file
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	content := "[Database]\nhost = localhost\n"
	tmpFile.Write([]byte(content))
	tmpFile.Close()

	// Parse, modify, and write
	file, _ := os.Open(tmpFile.Name())
	ini, _ := ParseIni(file)
	file.Close()

	ini.Set("Database", "port", "5432")

	outFile, _ := os.Create(tmpFile.Name())
	ini.Write(outFile)
	outFile.Close()

	// Verify
	file, _ = os.Open(tmpFile.Name())
	ini2, _ := ParseIni(file)
	file.Close()

	port, ok := ini2.Get("Database", "port")
	if !ok || port != "5432" {
		t.Fatalf("CLI write failed: expected '5432', got '%s'", port)
	}
}

// TestCLIMultipleOperations tests multiple read/write operations
func TestCLIMultipleOperations(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.Write([]byte("[Config]\n"))
	tmpFile.Close()

	// Perform multiple write operations
	file, _ := os.Open(tmpFile.Name())
	ini, _ := ParseIni(file)
	file.Close()

	operations := []struct {
		section string
		key     string
		value   string
	}{
		{"Config", "key1", "value1"},
		{"Config", "key2", "value2"},
		{"Server", "port", "8080"},
		{"Server", "host", "0.0.0.0"},
	}

	for _, op := range operations {
		ini.Set(op.section, op.key, op.value)
	}

	outFile, _ := os.Create(tmpFile.Name())
	ini.Write(outFile)
	outFile.Close()

	// Verify all operations
	file, _ = os.Open(tmpFile.Name())
	ini2, _ := ParseIni(file)
	file.Close()

	for _, op := range operations {
		val, ok := ini2.Get(op.section, op.key)
		if !ok || val != op.value {
			t.Fatalf("Operation failed: %s:%s = %s (expected %s)",
				op.section, op.key, val, op.value)
		}
	}
}

// TestCLIErrorHandling tests error handling
func TestCLIErrorHandling(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.Write([]byte("[Section]\nkey = value\n"))
	tmpFile.Close()

	file, _ := os.Open(tmpFile.Name())
	defer file.Close()

	ini, _ := ParseIni(file)

	// Test Set with invalid input
	err = ini.Set("Section", "key", strings.Repeat("x", MaxValueLength+1))
	if err == nil {
		t.Fatal("Should fail with value too long")
	}

	// Verify file not corrupted
	val, ok := ini.Get("Section", "key")
	if !ok || val != "value" {
		t.Fatal("File corrupted after failed operation")
	}
}

// TestCLISpecialCharacters tests handling of special characters
func TestCLISpecialCharacters(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.Write([]byte("[Section]\n"))
	tmpFile.Close()

	file, _ := os.Open(tmpFile.Name())
	ini, _ := ParseIni(file)
	file.Close()

	// Test various special characters that should work
	specialChars := []struct {
		name  string
		value string
	}{
		{"key1", "value with spaces"},
		{"key2", "value=with=equals"},
		{"key3", "value:with:colons"},
		{"key4", "value-with-dashes"},
		{"key5", "value_with_underscores"},
		{"key6", "value.with.dots"},
		{"key7", "value/with/slashes"},
	}

	for _, sc := range specialChars {
		ini.Set("Section", sc.name, sc.value)
	}

	outFile, _ := os.Create(tmpFile.Name())
	ini.Write(outFile)
	outFile.Close()

	// Verify
	file, _ = os.Open(tmpFile.Name())
	ini2, _ := ParseIni(file)
	file.Close()

	for _, sc := range specialChars {
		val, ok := ini2.Get("Section", sc.name)
		if !ok || val != sc.value {
			t.Fatalf("Special char handling failed: %s = %s (expected %s)",
				sc.name, val, sc.value)
		}
	}
}

// TestCLILargeFile tests handling of large INI files
func TestCLILargeFile(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Create a large INI file
	var buf bytes.Buffer
	numSections := 50
	keysPerSection := 50

	for s := 0; s < numSections; s++ {
		fmt.Fprintf(&buf, "[Section%d]\n", s)
		for k := 0; k < keysPerSection; k++ {
			fmt.Fprintf(&buf, "key%d = value%d_%d\n", k, s, k)
		}
	}

	tmpFile.Write(buf.Bytes())
	tmpFile.Close()

	// Parse the large file
	file, _ := os.Open(tmpFile.Name())
	ini, _ := ParseIni(file)
	file.Close()

	// Verify some random entries
	tests := []struct {
		section string
		key     string
		expected string
	}{
		{"Section0", "key0", "value0_0"},
		{"Section25", "key25", "value25_25"},
		{"Section49", "key49", "value49_49"},
	}

	for _, test := range tests {
		val, ok := ini.Get(test.section, test.key)
		if !ok || val != test.expected {
			t.Fatalf("Large file test failed: %s:%s = %s (expected %s)",
				test.section, test.key, val, test.expected)
		}
	}
}

// TestCLIFileNotFound tests handling of missing files
func TestCLIFileNotFound(t *testing.T) {
	// Try to open non-existent file
	_, err := os.Open("/nonexistent/file.ini")
	if err == nil {
		t.Fatal("Should fail when file doesn't exist")
	}
}

// TestCLIEmptyFile tests handling of empty files
func TestCLIEmptyFile(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.Close()

	file, _ := os.Open(tmpFile.Name())
	defer file.Close()

	ini, err := ParseIni(file)
	if err != nil {
		t.Fatalf("Failed to parse empty file: %v", err)
	}

	if len(ini.Sections) != 0 {
		t.Fatal("Empty file should result in empty sections")
	}
}

// TestCLIMixedContent tests mixed valid and invalid content
func TestCLIMixedContent(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	content := `[Valid]
key1 = value1
this is not valid
key2 = value2
[AnotherValid]
key3 = value3
	
; Comment line
key4 = value4
`
	tmpFile.Write([]byte(content))
	tmpFile.Close()

	file, _ := os.Open(tmpFile.Name())
	defer file.Close()

	ini, _ := ParseIni(file)

	// Verify valid entries are parsed despite invalid lines
	validEntries := []struct {
		section string
		key     string
		expected string
	}{
		{"Valid", "key1", "value1"},
		{"Valid", "key2", "value2"},
		{"AnotherValid", "key3", "value3"},
		{"AnotherValid", "key4", "value4"},
	}

	for _, entry := range validEntries {
		val, ok := ini.Get(entry.section, entry.key)
		if !ok || val != entry.expected {
			t.Fatalf("Mixed content test failed: %s:%s = %s (expected %s)",
				entry.section, entry.key, val, entry.expected)
		}
	}
}

// TestEndToEnd tests a complete workflow
func TestEndToEnd(t *testing.T) {
	// Create initial config
	tmpDir, err := ioutil.TempDir("", "test-config-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configPath := filepath.Join(tmpDir, "config.ini")

	// Step 1: Create initial config
	ini := NewIni()
	ini.Set("Database", "host", "localhost")
	ini.Set("Database", "port", "5432")
	ini.Set("Database", "user", "admin")

	configFile, _ := os.Create(configPath)
	ini.Write(configFile)
	configFile.Close()

	// Step 2: Read and modify config
	configFile, _ = os.Open(configPath)
	ini, _ = ParseIni(configFile)
	configFile.Close()

	ini.Set("Database", "port", "3306")
	ini.Set("Database", "password", "secret")

	configFile, _ = os.Create(configPath)
	ini.Write(configFile)
	configFile.Close()

	// Step 3: Verify final state
	configFile, _ = os.Open(configPath)
	ini, _ = ParseIni(configFile)
	configFile.Close()

	tests := []struct {
		section string
		key     string
		expected string
	}{
		{"Database", "host", "localhost"},
		{"Database", "port", "3306"},
		{"Database", "user", "admin"},
		{"Database", "password", "secret"},
	}

	for _, test := range tests {
		val, ok := ini.Get(test.section, test.key)
		if !ok || val != test.expected {
			t.Fatalf("End-to-end test failed: %s:%s = %s (expected %s)",
				test.section, test.key, val, test.expected)
		}
	}
}

// TestParseIniWithDifferentEncodings tests handling of UTF-8 content
func TestParseIniWithDifferentEncodings(t *testing.T) {
	content := "[Section]\nkey = 你好世界\n"
	r := strings.NewReader(content)

	ini, err := ParseIni(r)
	if err != nil {
		t.Fatalf("Failed to parse UTF-8 content: %v", err)
	}

	val, ok := ini.Get("Section", "key")
	if !ok || val != "你好世界" {
		t.Fatalf("UTF-8 handling failed: got '%s'", val)
	}
}
