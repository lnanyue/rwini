package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func init() {
	InitLogger(LogLevelError) // Suppress logs in tests
}

// createTempIni is a shared test helper to create a temp INI file
func createTempIni(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "test-*.ini")
	if err != nil {
		t.Fatalf("temp file create failed: %v", err)
	}
	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatalf("temp file write failed: %v", err)
	}
	f.Close()
	return f.Name()
}

func TestParseAndWriteOrder(t *testing.T) {
	iniContent := "" +
		"[Zeta]\n" +
		"zkey1 = zvalue1\n" +
		"zkey2 = zvalue2\n" +
		"[Alpha]\n" +
		"akey = av\n" +
		"bkey = bv\n"
	path := createTempIni(t, iniContent)
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open test file: %v", err)
	}
	defer f.Close()

	parsed, err := ParseIni(f)
	if err != nil {
		t.Fatalf("parse ini failed: %v", err)
	}
	// ensure keys exist
	if v, ok := parsed.Get("Zeta", "zkey1"); !ok || v != "zvalue1" {
		t.Fatalf("unexpected parsed value: %v %v", v, ok)
	}
	// write to buffer and check order
	buf := &bytes.Buffer{}
	if err := parsed.Write(buf); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	out := buf.String()
	// Expect Alpha before Zeta (alphabetical)
	alphaFirst := strings.Index(out, "[Alpha]") < strings.Index(out, "[Zeta]")
	if !alphaFirst {
		t.Fatalf("expected Alpha section before Zeta in output. Output:\n%s", out)
	}
	// Within Alpha, keys should be sorted: akey then bkey
	akeyIdx := strings.Index(out, "akey = av")
	bkeyIdx := strings.Index(out, "bkey = bv")
	if !(akeyIdx >= 0 && bkeyIdx > akeyIdx) {
		t.Fatalf("expected keys in Alpha section to be sorted. Output:\n%s", out)
	}
}
