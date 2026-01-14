package main

import (
	"bytes"
	"io/ioutil"
	"os"
	"strings"
	"testing"
)

func init() {
	InitLogger(LogLevelError) // Suppress logs in tests
}

// Helper to create a temp ini file with given content
func writeTempIni(t *testing.T, content string) string {
	t.Helper()
	f, err := ioutil.TempFile("", "test-*.ini")
	if err != nil {
		t.Fatalf("temp file create failed: %v", err)
	}
	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatalf("temp file write failed: %v", err)
	}
	f.Close()
	return f.Name()
}

func TestParseIni_BOM_FirstLine(t *testing.T) {
	content := "\uFEFF[Section]\nkey = value\n"
	path := writeTempIni(t, content)
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open test file: %v", err)
	}
	defer f.Close()

	ini, err := ParseIni(f)
	if err != nil {
		t.Fatalf("parse ini failed: %v", err)
	}
	if v, ok := ini.Get("Section", "key"); !ok || v != "value" {
		t.Fatalf("unexpected parsed value: %v %v", v, ok)
	}
}

func TestDefaultSection_WriteOrder(t *testing.T) {
	ini := NewIni()
	// Default section (empty) with a key
	if err := ini.Set("", "defkey", "defval"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	// Another real section with two keys to verify ordering
	if err := ini.Set("Alpha", "akey", "aval"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if err := ini.Set("Alpha", "bkey", "bval"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	buf := &bytes.Buffer{}
	if err := ini.Write(buf); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	out := buf.String()
	// Default section content should appear before any [Alpha] header
	defKeyIdx := strings.Index(out, "defkey = defval")
	alphaHeaderIdx := strings.Index(out, "[Alpha]")
	if defKeyIdx == -1 {
		t.Fatalf("default section key not found in output. Output:\n%s", out)
	}
	if alphaHeaderIdx == -1 {
		t.Fatalf("Alpha section header not found in output. Output:\n%s", out)
	}
	if defKeyIdx > alphaHeaderIdx {
		t.Fatalf("default section should appear before Alpha section. Output:\n%s", out)
	}
	// Within Alpha, keys should be sorted: akey then bkey
	akeyIdx := strings.Index(out, "akey = aval")
	bkeyIdx := strings.Index(out, "bkey = bv")
	if akeyIdx == -1 || bkeyIdx == -1 {
		t.Fatalf("Alpha section keys not found in output. Output:\n%s", out)
	}
	if akeyIdx > bkeyIdx {
		t.Fatalf("Alpha section keys are not sorted. Output:\n%s", out)
	}
}
