package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	inputFile := flag.String("i", "cookies.txt", "Input cookies file")
	outputFile := flag.String("o", "cookies_netscape.txt", "Output file in Netscape format")
	flag.Parse()

	if err := convertCookies(*inputFile, *outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully converted %s to %s\n", *inputFile, *outputFile)
}

func convertCookies(inputPath, outputPath string) error {
	// Open input file
	inFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inFile.Close()

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Write Netscape header
	fmt.Fprintln(outFile, "# Netscape HTTP Cookie File")
	fmt.Fprintln(outFile, "# This is a generated file! Do not edit.")
	fmt.Fprintln(outFile)

	// Parse input and convert
	scanner := bufio.NewScanner(inFile)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines
		if line == "" {
			continue
		}

		// Parse the line
		fields := strings.Split(line, "\t")
		if len(fields) < 5 {
			fmt.Fprintf(os.Stderr, "Warning: skipping line %d - not enough fields\n", lineNum)
			continue
		}

		// Extract fields from input format
		name := fields[0]
		value := fields[1]
		domain := fields[2]
		path := fields[3]
		expiryStr := fields[4]

		// Determine if domain flag should be TRUE (starts with .)
		domainFlag := "FALSE"
		if strings.HasPrefix(domain, ".") {
			domainFlag = "TRUE"
		}

		// Determine secure flag
		secure := "FALSE"
		if len(fields) >= 8 && fields[7] == "✓" {
			secure = "TRUE"
		}

		// Parse expiry date
		var expiration string
		if expiryStr == "Session" {
			// Session cookies expire at end of session (use 0)
			expiration = "0"
		} else {
			// Parse ISO 8601 format
			t, err := time.Parse(time.RFC3339, expiryStr)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: line %d - failed to parse expiry date '%s': %v\n", lineNum, expiryStr, err)
				// Default to a date in the future
				expiration = fmt.Sprintf("%d", time.Now().Add(365*24*time.Hour).Unix())
			} else {
				expiration = fmt.Sprintf("%d", t.Unix())
			}
		}

		// Write in Netscape format: domain \t flag \t path \t secure \t expiration \t name \t value
		fmt.Fprintf(outFile, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			domain, domainFlag, path, secure, expiration, name, value)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading input file: %w", err)
	}

	return nil
}
