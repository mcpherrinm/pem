package main

import (
	"bytes"
	"encoding/pem"
	"os"
	"strings"
	"testing"
)

func TestProcessFile(t *testing.T) {
	// Create a temporary test file
	testData := "Hello, World!\nThis is test data."
	testFile := "test_temp.txt"
	
	err := os.WriteFile(testFile, []byte(testData), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(testFile) // Clean up after test
	
	// Use a buffer to capture output
	var output bytes.Buffer
	
	// Test processFile
	err = processFile(testFile, "TEST DATA", &output)
	if err != nil {
		t.Fatalf("processFile failed: %v", err)
	}
	
	// Parse the PEM output
	block, _ := pem.Decode(output.Bytes())
	if block == nil {
		t.Fatal("Failed to decode PEM output")
	}
	
	// Verify PEM block type
	if block.Type != "TEST DATA" {
		t.Errorf("Expected PEM type 'TEST DATA', got '%s'", block.Type)
	}
	
	// Verify PEM block data
	if string(block.Bytes) != testData {
		t.Errorf("Expected PEM data '%s', got '%s'", testData, string(block.Bytes))
	}
}

func TestProcessFileNonexistentFile(t *testing.T) {
	// Use a buffer to capture output (even though we expect an error)
	var output bytes.Buffer
	
	// Test with non-existent file
	err := processFile("nonexistent_file.txt", "TEST", &output)
	
	if err == nil {
		t.Fatal("Expected error for non-existent file, got nil")
	}
	
	// Check that error message contains expected content
	if !strings.Contains(err.Error(), "no such file or directory") && !strings.Contains(err.Error(), "cannot find the file") {
		t.Errorf("Expected file not found error, got: %v", err)
	}
}

func TestProcessFileEmptyFile(t *testing.T) {
	// Create an empty test file
	testFile := "empty_test.txt"
	err := os.WriteFile(testFile, []byte(""), 0644)
	if err != nil {
		t.Fatalf("Failed to create empty test file: %v", err)
	}
	defer os.Remove(testFile)
	
	// Use a buffer to capture output
	var output bytes.Buffer
	
	// Test processFile with empty file
	err = processFile(testFile, "EMPTY", &output)
	if err != nil {
		t.Fatalf("processFile failed with empty file: %v", err)
	}
	
	// Parse the PEM output
	block, _ := pem.Decode(output.Bytes())
	if block == nil {
		t.Fatal("Failed to decode PEM output for empty file")
	}
	
	// Verify PEM block type
	if block.Type != "EMPTY" {
		t.Errorf("Expected PEM type 'EMPTY', got '%s'", block.Type)
	}
	
	// Verify empty data
	if len(block.Bytes) != 0 {
		t.Errorf("Expected empty PEM data, got %d bytes", len(block.Bytes))
	}
}

func TestProcessFileBinaryData(t *testing.T) {
	// Create a test file with binary data
	binaryData := []byte{0x00, 0x01, 0x02, 0x03, 0xFF, 0xFE, 0xFD}
	testFile := "binary_test.bin"
	
	err := os.WriteFile(testFile, binaryData, 0644)
	if err != nil {
		t.Fatalf("Failed to create binary test file: %v", err)
	}
	defer os.Remove(testFile)
	
	// Use a buffer to capture output
	var output bytes.Buffer
	
	// Test processFile with binary data
	err = processFile(testFile, "BINARY", &output)
	if err != nil {
		t.Fatalf("processFile failed with binary file: %v", err)
	}
	
	// Parse the PEM output
	block, _ := pem.Decode(output.Bytes())
	if block == nil {
		t.Fatal("Failed to decode PEM output for binary file")
	}
	
	// Verify PEM block type
	if block.Type != "BINARY" {
		t.Errorf("Expected PEM type 'BINARY', got '%s'", block.Type)
	}
	
	// Verify binary data is preserved
	if !bytes.Equal(block.Bytes, binaryData) {
		t.Errorf("Binary data was not preserved correctly")
	}
}