package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// parseAndValidateFlags parses and validates command line parameters.
func parseAndValidateFlags() (fpath, section, key, val string, read, write, debug bool, logLevelVal int, err error) {
	flag.StringVar(&fpath, "f", "", "ini file path")
	flag.StringVar(&section, "s", "", "section name")
	flag.StringVar(&key, "k", "", "key name")
	flag.StringVar(&val, "v", "", "value")
	flag.BoolVar(&read, "r", false, "read value of the key in the section")
	flag.BoolVar(&write, "w", false, "write value to the key in the section")
	flag.BoolVar(&debug, "d", false, "show debug information")
	flag.IntVar(&logLevelVal, "log", 1, "log level (0=error, 1=warn, 2=info, 3=debug)")

	flag.Parse()

	if fpath == "" {
		return "", "", "", "", false, false, false, 0, fmt.Errorf("file path is required")
	}

	if debug {
		logLevelVal = LogLevelDebug
	}

	return fpath, section, key, val, read, write, debug, logLevelVal, nil
}

// setupFileProcessing sets up file processing and returns file info and handle.
func setupFileProcessing(fpath string) (abs string, fileInfo os.FileInfo, file *os.File, err error) {
	abs, err = filepath.Abs(fpath)
	if err != nil {
		return "", nil, nil, fmt.Errorf("invalid file path '%s': %w", fpath, err)
	}

	fileInfo, err = os.Stat(abs)
	if err != nil {
		return "", nil, nil, fmt.Errorf("cannot access file '%s': %w", abs, err)
	}

	file, err = os.Open(abs)
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to open file '%s': %w", abs, err)
	}

	return abs, fileInfo, file, nil
}

// performReadOperation performs a read operation.
func performReadOperation(ini *Ini, section, key string) {
	if section == "" || key == "" {
		err := fmt.Errorf("section and key must be specified for read operation")
		LogMessage(LogLevelError, "Invalid read arguments: %v", err)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	LogMessage(LogLevelInfo, "Reading value: section=%s, key=%s", section, key)
	if v, ok := ini.Get(section, key); ok {
		fmt.Println(v)
		LogMessage(LogLevelInfo, "Read successful: value=%s", v)
	} else {
		fmt.Println("")
		LogMessage(LogLevelWarn, "Key not found: section=%s, key=%s", section, key)
	}
}

// performWriteOperation performs a write operation.
func performWriteOperation(ini *Ini, abs, section, key, val string) {
	if section == "" || key == "" {
		err := fmt.Errorf("section and key must be specified for write operation")
		LogMessage(LogLevelError, "Invalid write arguments: %v", err)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	LogMessage(LogLevelInfo, "Writing value: section=%s, key=%s, value=%s", section, key, val)
	if err := ini.Set(section, key, val); err != nil {
		LogMessage(LogLevelError, "Failed to validate input: %v", err)
		fmt.Fprintf(os.Stderr, "Error: invalid input - %v\n", err)
		os.Exit(1)
	}

	out, err := os.Create(abs)
	if err != nil {
		LogMessage(LogLevelError, "Failed to create output file %s: %v", abs, err)
		fmt.Fprintf(os.Stderr, "Error: failed to create output file '%s': %v\n", abs, err)
		os.Exit(1)
	}
	defer func() {
		if err := out.Close(); err != nil {
			LogMessage(LogLevelError, "Failed to close output file: %v", err)
		}
	}()

	if err := ini.Write(out); err != nil {
		LogMessage(LogLevelError, "Failed to write INI file: %v", err)
		fmt.Fprintf(os.Stderr, "Error: failed to write INI file: %v\n", err)
		os.Exit(1)
	}

	LogMessage(LogLevelInfo, "Write operation completed successfully")
}

// performDefaultReadOperation performs default read operation.
func performDefaultReadOperation(ini *Ini, section, key string) {
	LogMessage(LogLevelInfo, "No operation specified, defaulting to read mode")

	if section == "" || key == "" {
		err := fmt.Errorf("section and key must be specified for default read operation")
		LogMessage(LogLevelError, "Invalid default read arguments: %v", err)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintln(os.Stderr, "Usage: readini -f <file> [-r|-w] [-s section -k key -v value]")
		fmt.Fprintln(os.Stderr, "  Default: read mode (requires -s section -k key)")
		os.Exit(1)
	}

	LogMessage(LogLevelInfo, "Default read: section=%s, key=%s", section, key)
	if v, ok := ini.Get(section, key); ok {
		fmt.Println(v)
		LogMessage(LogLevelInfo, "Default read successful: value=%s", v)
	} else {
		fmt.Println("")
		LogMessage(LogLevelWarn, "Key not found in default read: section=%s, key=%s", section, key)
	}
}

// showDebugInfo displays all sections and their key-value pairs.
func showDebugInfo(ini *Ini) {
	LogMessage(LogLevelDebug, "Debug mode enabled, showing all sections:")
	allData := ini.GetAll()
	for sec, m := range allData {
		LogMessage(LogLevelDebug, "section[%s]", sec)
		for key, value := range m {
			LogMessage(LogLevelDebug, "  %s = %s", key, value)
		}
	}
}

func main() {
	fpath, section, key, val, read, write, debug, logLevelVal, err := parseAndValidateFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "usage: readini -f <file> [-r|-w] [-s section -k key -v value]...\n")
		flag.Usage()
		os.Exit(2)
	}

	InitLogger(logLevelVal)
	LogMessage(LogLevelInfo, "readini started with file: %s", fpath)

	startTime := time.Now()
	defer func() {
		duration := time.Since(startTime)
		LogMessage(LogLevelInfo, "readini completed in %v", duration)
	}()

	// Setup file processing
	abs, fileInfo, file, err := setupFileProcessing(fpath)
	if err != nil {
		LogMessage(LogLevelError, "%v", err)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := file.Close(); err != nil {
			LogMessage(LogLevelError, "Failed to close file %s: %v", abs, err)
		}
	}()

	LogMessage(LogLevelInfo, "Processing file: %s (size: %d bytes)", abs, fileInfo.Size())

	// Parse INI file
	ini, err := ParseIni(file)
	if err != nil {
		LogMessage(LogLevelError, "Failed to parse INI file %s: %v", abs, err)
		fmt.Fprintf(os.Stderr, "Error: failed to parse INI file '%s': %v\n", abs, err)
		os.Exit(1)
	}

	// Display debug info
	if debug {
		showDebugInfo(ini)
	}

	// Perform appropriate operation
	if read {
		performReadOperation(ini, section, key)
	} else if write {
		performWriteOperation(ini, abs, section, key, val)
	} else {
		performDefaultReadOperation(ini, section, key)
	}
}
