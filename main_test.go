package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestMainOutput(t *testing.T) {
	// Save original stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Run main
	main()

	// Restore stdout and get output
	w.Close()
	os.Stdout = oldStdout
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r)
	if err != nil {
		t.Fatalf("Failed to read stdout: %v", err)
	}
	output := buf.String()

	expectedLines := []string{
		"You are an adult.",
		"Age check completed.",
		"Thank you for using our service.",
		"Have a great day!",
		"Goodbye!",
	}

	for _, line := range expectedLines {
		if !strings.Contains(output, line) {
			t.Errorf("Expected output to contain %q, but it did not.\nFull output:\n%s", line, output)
		}
	}
}

// We recommend installing an extension to run go tests.