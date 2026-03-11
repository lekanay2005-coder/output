package main // same program

import (
	"errors"  // Used to create error messages
	"os"      // Used to read command arguments
	"strings" // Used to check text
)

// ParseArgs reads the command line arguments
func ParseArgs() (string, string, string, error) {

	// The program expects exactly 3 arguments after "go run ."
	// Example:
	// --output=result.txt
	// "HELLO"
	// standard
	if len(os.Args) != 4 {
		return "", "", "", errors.New("bad args")
	}

	// First argument
	flag := os.Args[1]

	// Check if the argument starts with "--output="
	if !strings.HasPrefix(flag, "--output=") {
		return "", "", "", errors.New("bad flag")
	}

	// Remove "--output=" and keep only the file name
	output := strings.TrimPrefix(flag, "--output=")

	// The text the user typed
	text := os.Args[2]

	// The banner name (standard / shadow / thinkertoy)
	banner := os.Args[3]

	// Return all values
	return output, text, banner, nil
}