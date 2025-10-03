package main

import (
	"encoding/pem"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	// Define command line flags
	typeFlag := flag.String("type", "", "PEM block type")
	flag.Parse()

	// Check if type flag is provided
	if *typeFlag == "" {
		fmt.Fprintf(os.Stderr, "Error: type flag is required\n")
		fmt.Fprintf(os.Stderr, "Usage: %s -type <TYPE> <file1> [file2] ...\n", os.Args[0])
		os.Exit(1)
	}

	// Get file arguments
	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Error: at least one file must be specified\n")
		fmt.Fprintf(os.Stderr, "Usage: %s -type <TYPE> <file1> [file2] ...\n", os.Args[0])
		os.Exit(1)
	}

	// Process each file
	for _, filename := range files {
		err := processFile(filename, *typeFlag, os.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing file %s: %v\n", filename, err)
			os.Exit(1)
		}
	}
}

func processFile(filename, pemType string, writer io.Writer) error {
	// Open and read the file
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	// Create PEM block
	block := &pem.Block{
		Type:  pemType,
		Bytes: data,
	}

	// Encode and output to writer
	err = pem.Encode(writer, block)
	if err != nil {
		return err
	}

	return nil
}
