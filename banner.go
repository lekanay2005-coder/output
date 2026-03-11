package main

import (
	"errors"
	"os"
	"strings"
)

// GenerateASCII converts normal text into ASCII art
func GenerateASCII(text, banner string) (string, error) {

	// Read the banner file
	// Example: standard.txt
	data, err := os.ReadFile(banner + ".txt")

	// If the banner file does not exist
	if err != nil {
		return "", errors.New("banner file not found")
	}

	// Split the whole file into many lines
	lines := strings.Split(string(data), "\n")

	// This will store the final ASCII art
	result := ""

	// Each ASCII letter is made of 8 rows
	for i := 0; i < 8; i++ {

		// Loop through every character in the text
		for _, char := range text {

			// Find where the letter starts in the banner file
			// ASCII starts at 32 (space)
			index := (int(char) - 32) * 9

			// Add the correct row of the letter
			result += lines[index+i]
		}

		// Move to the next line
		result += "\n"
	}

	return result, nil
}