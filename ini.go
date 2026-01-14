package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Ini represents a parsed INI configuration file.
type Ini struct {
	// Sections holds the parsed configuration data.
	Sections map[string]map[string]string
	// mu protects concurrent access to Sections.
	mu sync.RWMutex
}

// Logger global logger instance
var (
	logger   *log.Logger
	logLevel int
)

const (
	// LogLevelError shows only errors
	LogLevelError = iota
	// LogLevelWarn shows errors and warnings
	LogLevelWarn
	// LogLevelInfo shows errors, warnings, and info
	LogLevelInfo
	// LogLevelDebug shows all messages including debug
	LogLevelDebug

	// Security constraints
	// MaxSectionLength maximum length for section names
	MaxSectionLength = 256
	// MaxKeyLength maximum length for key names
	MaxKeyLength = 256
	// MaxValueLength maximum length for values (64KB)
	MaxValueLength = 65536
)

// NewIni creates a new Ini instance.
func NewIni() *Ini {
	return &Ini{
		Sections: make(map[string]map[string]string),
		mu:       sync.RWMutex{},
	}
}

// InitLogger initializes the logging system.
func InitLogger(level int) {
	logLevel = level
	logger = log.New(os.Stderr, "[INI] ", log.LstdFlags|log.Lmicroseconds)
}

// LogMessage outputs a log message at the specified level.
func LogMessage(level int, format string, args ...interface{}) {
	if level <= logLevel {
		var prefix string
		switch level {
		case LogLevelError:
			prefix = "ERROR"
		case LogLevelWarn:
			prefix = "WARN"
		case LogLevelInfo:
			prefix = "INFO"
		case LogLevelDebug:
			prefix = "DEBUG"
		}
		logger.Printf("[%s] %s", prefix, fmt.Sprintf(format, args...))
	}
}

// validateKey validates section and key names.
func validateKey(s string) error {
	if len(s) == 0 {
		return fmt.Errorf("key cannot be empty")
	}
	if len(s) > MaxKeyLength {
		return fmt.Errorf("key exceeds maximum length of %d characters", MaxKeyLength)
	}
	// Check for dangerous characters
	if strings.Contains(s, "\x00") {
		return fmt.Errorf("key contains null byte")
	}
	return nil
}

// validateValue validates value strings.
func validateValue(s string) error {
	if len(s) > MaxValueLength {
		return fmt.Errorf("value exceeds maximum length of %d characters", MaxValueLength)
	}
	// Check for dangerous characters
	if strings.Contains(s, "\x00") {
		return fmt.Errorf("value contains null byte")
	}
	return nil
}

// Set adds or updates a key-value pair in a section. Returns error if validation fails.
func (ini *Ini) Set(section, key, value string) error {
	// Validate inputs
	// Section can be empty (default section)
	if section != "" {
		if err := validateKey(section); err != nil {
			return fmt.Errorf("invalid section: %w", err)
		}
	}
	if err := validateKey(key); err != nil {
		return fmt.Errorf("invalid key: %w", err)
	}
	if err := validateValue(value); err != nil {
		return fmt.Errorf("invalid value: %w", err)
	}

	ini.mu.Lock()
	defer ini.mu.Unlock()

	sec, ok := ini.Sections[section]
	if !ok {
		sec = make(map[string]string)
		ini.Sections[section] = sec
	}
	sec[key] = value
	LogMessage(LogLevelDebug, "Set: section=%s, key=%s, value=%s", section, key, value)
	return nil
}

// Get retrieves a value from a section. Returns empty string and false if not found.
func (ini *Ini) Get(section, key string) (string, bool) {
	ini.mu.RLock()
	defer ini.mu.RUnlock()

	sec, ok := ini.Sections[section]
	if !ok {
		LogMessage(LogLevelDebug, "Get: section %s not found", section)
		return "", false
	}
	val, ok := sec[key]
	if ok {
		LogMessage(LogLevelDebug, "Get: section=%s, key=%s, value=%s", section, key, val)
	} else {
		LogMessage(LogLevelDebug, "Get: key %s not found in section %s", key, section)
	}
	return val, ok
}

// ParseIni parses an INI file from reader with performance optimizations.
func ParseIni(r io.Reader) (*Ini, error) {
	startTime := time.Now()
	LogMessage(LogLevelInfo, "Starting INI parsing")

	ini := NewIni()
	section := ""
	sc := bufio.NewScanner(r)

	// Pre-allocate buffer for large file performance
	const maxTokenSize = 1024 * 1024 // 1MB
	buffer := make([]byte, maxTokenSize)
	sc.Buffer(buffer, maxTokenSize)

	lineNo := 0
	entryCount := 0

	for sc.Scan() {
		line := sc.Text()
		lineNo++

		// remove BOM if present on first line
		if lineNo == 1 && strings.HasPrefix(line, "\uFEFF") {
			line = strings.TrimPrefix(line, "\uFEFF")
			LogMessage(LogLevelDebug, "Removed BOM from first line")
		}
		// Quick check for empty and comment lines
		if len(line) == 0 {
			continue
		}

		// Optimized comment checking
		firstChar := line[0]
		if firstChar == ';' || firstChar == '#' || firstChar == ' ' || firstChar == '\t' {
			trim := strings.TrimSpace(line)
			if trim == "" || trim[0] == ';' || trim[0] == '#' {
				continue
			}
		}

		// Optimized section parsing
		if firstChar == '[' && len(line) > 2 && line[len(line)-1] == ']' {
			section = strings.TrimSpace(line[1 : len(line)-1])
			ini.mu.Lock()
			if _, ok := ini.Sections[section]; !ok {
				ini.Sections[section] = make(map[string]string)
			}
			ini.mu.Unlock()
			LogMessage(LogLevelDebug, "Found section: %s", section)
			continue
		}

		// key=value pair - optimized parsing
		sepIdx := strings.IndexByte(line, '=')
		if sepIdx == -1 {
			sepIdx = strings.IndexByte(line, ':')
		}
		if sepIdx == -1 {
			LogMessage(LogLevelWarn, "Invalid line %d: %s", lineNo, line)
			continue // Skip invalid line instead of returning error
		}

		key := strings.TrimSpace(line[:sepIdx])
		val := strings.TrimSpace(line[sepIdx+1:])

		if key != "" {
			if err := ini.Set(section, key, val); err != nil {
				LogMessage(LogLevelWarn, "Failed to set key-value pair at line %d: %v", lineNo, err)
				continue // Skip invalid entries
			}
			entryCount++
		}
	}

	if err := sc.Err(); err != nil {
		LogMessage(LogLevelError, "Scanner error: %v", err)
		return nil, fmt.Errorf("scan error at line %d: %w", lineNo, err)
	}

	duration := time.Since(startTime)
	LogMessage(LogLevelInfo, "INI parsing completed: %d lines, %d entries in %v", lineNo, entryCount, duration)

	return ini, nil
}

// Write writes INI content to writer with performance optimizations.
func (ini *Ini) Write(w io.Writer) error {
	startTime := time.Now()
	LogMessage(LogLevelInfo, "Starting INI writing")

	ini.mu.RLock()
	defer ini.mu.RUnlock()

	// Pre-allocate capacity to reduce memory reallocations
	sections := make([]string, 0, len(ini.Sections))
	for s := range ini.Sections {
		sections = append(sections, s)
	}
	sort.Strings(sections)

	// Use bufio.Writer for better write performance
	bw := bufio.NewWriterSize(w, 65536) // 64KB buffer
	defer bw.Flush()

	writtenBytes := 0

	for i, section := range sections {
		if i > 0 {
			n, err := bw.WriteString("\n")
			if err != nil {
				return fmt.Errorf("failed to write newline: %w", err)
			}
			writtenBytes += n
		}

		if section != "" {
			n, err := bw.WriteString("[" + section + "]\n")
			if err != nil {
				return fmt.Errorf("failed to write section [%s]: %w", section, err)
			}
			writtenBytes += n
		}

		keys := make([]string, 0, len(ini.Sections[section]))
		for k := range ini.Sections[section] {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			v := ini.Sections[section][k]
			line := k + " = " + v + "\n"
			n, err := bw.WriteString(line)
			if err != nil {
				return fmt.Errorf("failed to write key-value pair %s=%s: %w", k, v, err)
			}
			writtenBytes += n
		}
	}

	duration := time.Since(startTime)
	LogMessage(LogLevelInfo, "INI writing completed: %d sections, %d bytes in %v", len(sections), writtenBytes, duration)

	return nil
}

// GetAll returns all sections and their key-value pairs (for debugging).
func (ini *Ini) GetAll() map[string]map[string]string {
	ini.mu.RLock()
	defer ini.mu.RUnlock()

	// Create a copy to avoid concurrent modification
	result := make(map[string]map[string]string)
	for section, keys := range ini.Sections {
		result[section] = make(map[string]string)
		for key, val := range keys {
			result[section][key] = val
		}
	}
	return result
}
