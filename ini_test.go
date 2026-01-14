package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func init() {
	InitLogger(LogLevelError) // Suppress logs in tests
}

// TestNewIni tests Ini struct initialization
func TestNewIni(t *testing.T) {
	ini := NewIni()
	if ini == nil {
		t.Fatal("NewIni returned nil")
	}
	if len(ini.Sections) != 0 {
		t.Fatal("NewIni should initialize with empty sections")
	}
}

// TestSetValidInputs tests Set with valid inputs
func TestSetValidInputs(t *testing.T) {
	ini := NewIni()
	err := ini.Set("Section1", "key1", "value1")
	if err != nil {
		t.Fatalf("Set failed with valid inputs: %v", err)
	}

	val, ok := ini.Get("Section1", "key1")
	if !ok || val != "value1" {
		t.Fatalf("Expected 'value1', got '%s', ok=%v", val, ok)
	}
}

// TestSetOverwrite tests overwriting existing key
func TestSetOverwrite(t *testing.T) {
	ini := NewIni()
	ini.Set("Section1", "key1", "value1")
	ini.Set("Section1", "key1", "value2")

	val, ok := ini.Get("Section1", "key1")
	if !ok || val != "value2" {
		t.Fatalf("Expected 'value2', got '%s'", val)
	}
}

// TestSetEmptyKey tests Set with empty key
func TestSetEmptyKey(t *testing.T) {
	ini := NewIni()
	err := ini.Set("Section1", "", "value")
	if err == nil {
		t.Fatal("Set should fail with empty key")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Fatalf("Expected error about empty key, got: %v", err)
	}
}

// TestSetKeyTooLong tests Set with overly long key
func TestSetKeyTooLong(t *testing.T) {
	ini := NewIni()
	longKey := strings.Repeat("a", MaxKeyLength+1)
	err := ini.Set("Section1", longKey, "value")
	if err == nil {
		t.Fatal("Set should fail with too-long key")
	}
}

// TestSetValueTooLong tests Set with overly long value
func TestSetValueTooLong(t *testing.T) {
	ini := NewIni()
	longVal := strings.Repeat("a", MaxValueLength+1)
	err := ini.Set("Section1", "key", longVal)
	if err == nil {
		t.Fatal("Set should fail with too-long value")
	}
}

// TestSetNullByteInKey tests Set with null byte in key
func TestSetNullByteInKey(t *testing.T) {
	ini := NewIni()
	err := ini.Set("Section\x00", "key", "value")
	if err == nil {
		t.Fatal("Set should fail with null byte in section")
	}
}

// TestSetNullByteInValue tests Set with null byte in value
func TestSetNullByteInValue(t *testing.T) {
	ini := NewIni()
	err := ini.Set("Section", "key", "val\x00ue")
	if err == nil {
		t.Fatal("Set should fail with null byte in value")
	}
}

// TestGetNotFound tests Get for non-existent key
func TestGetNotFound(t *testing.T) {
	ini := NewIni()
	val, ok := ini.Get("NoSection", "NoKey")
	if ok {
		t.Fatal("Get should return false for non-existent key")
	}
	if val != "" {
		t.Fatalf("Get should return empty string, got '%s'", val)
	}
}

// TestGetMultipleSections tests Get with multiple sections
func TestGetMultipleSections(t *testing.T) {
	ini := NewIni()
	ini.Set("Section1", "key1", "value1")
	ini.Set("Section2", "key2", "value2")

	val1, ok1 := ini.Get("Section1", "key1")
	val2, ok2 := ini.Get("Section2", "key2")

	if !ok1 || val1 != "value1" || !ok2 || val2 != "value2" {
		t.Fatal("Failed to get values from multiple sections")
	}
}

// TestParseIniBasic tests basic INI parsing
func TestParseIniBasic(t *testing.T) {
	content := "[Section1]\nkey1 = value1\nkey2 = value2\n"
	r := strings.NewReader(content)

	ini, err := ParseIni(r)
	if err != nil {
		t.Fatalf("ParseIni failed: %v", err)
	}

	val, ok := ini.Get("Section1", "key1")
	if !ok || val != "value1" {
		t.Fatalf("Expected 'value1', got '%s'", val)
	}
}

// TestParseIniWithBOM tests BOM handling
func TestParseIniWithBOM(t *testing.T) {
	content := "\uFEFF[Section]\nkey = value\n"
	r := strings.NewReader(content)

	ini, err := ParseIni(r)
	if err != nil {
		t.Fatalf("ParseIni with BOM failed: %v", err)
	}

	val, ok := ini.Get("Section", "key")
	if !ok || val != "value" {
		t.Fatalf("Failed to parse INI with BOM")
	}
}

// TestParseIniComments tests comment handling
func TestParseIniComments(t *testing.T) {
	content := "[Section]\n; This is a comment\nkey = value\n# Another comment\n"
	r := strings.NewReader(content)

	ini, err := ParseIni(r)
	if err != nil {
		t.Fatalf("ParseIni with comments failed: %v", err)
	}

	val, ok := ini.Get("Section", "key")
	if !ok || val != "value" {
		t.Fatalf("Failed to parse INI with comments")
	}
}

// TestParseIniColonSeparator tests colon separator support
func TestParseIniColonSeparator(t *testing.T) {
	content := "[Section]\nkey: value\n"
	r := strings.NewReader(content)

	ini, err := ParseIni(r)
	if err != nil {
		t.Fatalf("ParseIni with colon separator failed: %v", err)
	}

	val, ok := ini.Get("Section", "key")
	if !ok || val != "value" {
		t.Fatalf("Failed to parse INI with colon separator")
	}
}

// TestParseIniInvalidLines tests skipping invalid lines
func TestParseIniInvalidLines(t *testing.T) {
	content := "[Section]\nkey1 = value1\ninvalid line without separator\nkey2 = value2\n"
	r := strings.NewReader(content)

	ini, err := ParseIni(r)
	if err != nil {
		t.Fatalf("ParseIni with invalid lines failed: %v", err)
	}

	val1, ok1 := ini.Get("Section", "key1")
	val2, ok2 := ini.Get("Section", "key2")

	if !ok1 || val1 != "value1" || !ok2 || val2 != "value2" {
		t.Fatal("ParseIni should skip invalid lines and continue parsing")
	}
}

// TestParseIniEmptyLines tests handling of empty lines
func TestParseIniEmptyLines(t *testing.T) {
	content := "[Section1]\nkey1 = value1\n\n\n[Section2]\nkey2 = value2\n"
	r := strings.NewReader(content)

	ini, err := ParseIni(r)
	if err != nil {
		t.Fatalf("ParseIni with empty lines failed: %v", err)
	}

	val1, _ := ini.Get("Section1", "key1")
	val2, _ := ini.Get("Section2", "key2")

	if val1 != "value1" || val2 != "value2" {
		t.Fatal("ParseIni should handle empty lines correctly")
	}
}

// TestWriteIniBasic tests basic INI writing
func TestWriteIniBasic(t *testing.T) {
	ini := NewIni()
	ini.Set("Section1", "key1", "value1")
	ini.Set("Section1", "key2", "value2")

	buf := &bytes.Buffer{}
	err := ini.Write(buf)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "[Section1]") {
		t.Fatal("Output missing section header")
	}
	if !strings.Contains(output, "key1 = value1") {
		t.Fatal("Output missing key-value pair")
	}
}

// TestWriteIniOrdering tests section and key ordering
func TestWriteIniOrdering(t *testing.T) {
	ini := NewIni()
	ini.Set("Zebra", "z1", "v1")
	ini.Set("Apple", "a1", "v1")
	ini.Set("Apple", "b1", "v2")

	buf := &bytes.Buffer{}
	ini.Write(buf)
	output := buf.String()

	// Sections should be alphabetically ordered
	appleIdx := strings.Index(output, "[Apple]")
	zebraIdx := strings.Index(output, "[Zebra]")
	if appleIdx == -1 || zebraIdx == -1 || appleIdx > zebraIdx {
		t.Fatal("Sections not in alphabetical order")
	}

	// Keys within section should be ordered
	a1Idx := strings.Index(output, "a1 = ")
	b1Idx := strings.Index(output, "b1 = ")
	if a1Idx == -1 || b1Idx == -1 || a1Idx > b1Idx {
		t.Fatal("Keys not in alphabetical order")
	}
}

// TestWriteIniEmptySection tests writing empty sections
func TestWriteIniEmptySection(t *testing.T) {
	ini := NewIni()
	ini.Set("", "key", "value") // Default section

	buf := &bytes.Buffer{}
	err := ini.Write(buf)
	if err != nil {
		t.Fatalf("Write with empty section failed: %v", err)
	}

	output := buf.String()
	// Default section should not have header
	if strings.Contains(output, "[]") {
		t.Fatal("Default section should not have header")
	}
	if !strings.Contains(output, "key = value") {
		t.Fatal("Default section key-value missing")
	}
}

// TestRoundTrip tests parse -> write -> parse consistency
func TestRoundTrip(t *testing.T) {
	original := "[Section1]\nkey1 = value1\nkey2 = value2\n[Section2]\nkey3 = value3\n"
	r := strings.NewReader(original)

	ini1, _ := ParseIni(r)
	buf := &bytes.Buffer{}
	ini1.Write(buf)

	ini2, _ := ParseIni(bytes.NewReader(buf.Bytes()))

	// Verify values are preserved
	tests := []struct {
		section, key, expected string
	}{
		{"Section1", "key1", "value1"},
		{"Section1", "key2", "value2"},
		{"Section2", "key3", "value3"},
	}

	for _, test := range tests {
		val, ok := ini2.Get(test.section, test.key)
		if !ok || val != test.expected {
			t.Fatalf("Round-trip failed for %s:%s, expected '%s', got '%s'",
				test.section, test.key, test.expected, val)
		}
	}
}

// TestGetAll tests GetAll method
func TestGetAll(t *testing.T) {
	ini := NewIni()
	ini.Set("Section1", "key1", "value1")
	ini.Set("Section2", "key2", "value2")

	allData := ini.GetAll()

	if len(allData) != 2 {
		t.Fatalf("Expected 2 sections, got %d", len(allData))
	}

	if val, ok := allData["Section1"]["key1"]; !ok || val != "value1" {
		t.Fatal("GetAll returned incorrect data")
	}
}

// BenchmarkParseIni benchmarks INI parsing
func BenchmarkParseIni(b *testing.B) {
	content := generateLargeINI(1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := strings.NewReader(content)
		ParseIni(r)
	}
}

// BenchmarkWrite benchmarks INI writing
func BenchmarkWrite(b *testing.B) {
	ini := NewIni()
	for i := 0; i < 100; i++ {
		for j := 0; j < 100; j++ {
			ini.Set(fmt.Sprintf("Section%d", i), fmt.Sprintf("key%d", j), fmt.Sprintf("value%d", j))
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ini.Write(io.Discard)
	}
}

// BenchmarkConcurrentAccess benchmarks concurrent access
func BenchmarkConcurrentAccess(b *testing.B) {
	ini := NewIni()
	for i := 0; i < 100; i++ {
		ini.Set(fmt.Sprintf("Section%d", i), "key", "value")
	}

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			ini.Get(fmt.Sprintf("Section%d", i%100), "key")
			i++
		}
	})
}

// Helper function to generate large INI content
func generateLargeINI(sections int) string {
	var buf bytes.Buffer
	for i := 0; i < sections; i++ {
		fmt.Fprintf(&buf, "[Section%d]\n", i)
		for j := 0; j < 10; j++ {
			fmt.Fprintf(&buf, "key%d = value%d\n", j, j)
		}
	}
	return buf.String()
}

// TestParseIniLargeFile tests parsing of large INI files
func TestParseIniLargeFile(t *testing.T) {
	content := generateLargeINI(100)
	r := strings.NewReader(content)

	startTime := time.Now()
	ini, err := ParseIni(r)
	duration := time.Since(startTime)

	if err != nil {
		t.Fatalf("ParseIni failed on large file: %v", err)
	}

	// Verify some values
	val, ok := ini.Get("Section50", "key5")
	if !ok || val != "value5" {
		t.Fatal("Failed to parse large INI file correctly")
	}

	// Should complete in reasonable time (< 1 second for 100 sections)
	if duration > time.Second {
		t.Logf("Warning: Parsing large file took %v", duration)
	}
}

// TestParseIniFromFile tests parsing from actual file
func TestParseIniFromFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	content := "[TestSection]\nkey1 = value1\n"
	if _, err := tmpFile.Write([]byte(content)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	file, err := os.Open(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to open temp file: %v", err)
	}
	defer file.Close()

	ini, err := ParseIni(file)
	if err != nil {
		t.Fatalf("ParseIni from file failed: %v", err)
	}

	val, ok := ini.Get("TestSection", "key1")
	if !ok || val != "value1" {
		t.Fatal("Failed to parse INI from file")
	}
}

// TestWriteIniToFile tests writing to actual file
func TestWriteIniToFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test-*.ini")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	ini := NewIni()
	ini.Set("Section", "key", "value")

	file, err := os.Create(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer file.Close()

	err = ini.Write(file)
	if err != nil {
		t.Fatalf("Write to file failed: %v", err)
	}

	// Read back and verify
	file2, _ := os.Open(tmpFile.Name())
	defer file2.Close()

	ini2, _ := ParseIni(file2)
	val, ok := ini2.Get("Section", "key")
	if !ok || val != "value" {
		t.Fatal("File round-trip failed")
	}
}

// TestParseIniWhitespace tests whitespace handling
func TestParseIniWhitespace(t *testing.T) {
	content := "[Section]\n  key  =  value  \n"
	r := strings.NewReader(content)

	ini, _ := ParseIni(r)
	val, ok := ini.Get("Section", "key")

	// Keys and values should be trimmed
	if !ok || val != "value" {
		t.Fatalf("Whitespace handling failed: got '%s'", val)
	}
}
