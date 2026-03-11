package main

import "os"

// WriteToFile saves text into a file
func WriteToFile(filename, content string) error {

	// Convert the text into bytes and write it to the file
	return os.WriteFile(filename, []byte(content), 0644)
}