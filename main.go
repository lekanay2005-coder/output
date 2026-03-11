package main // This tells Go this is the main program

import "fmt" // Used to print messages to the terminal

func main() {

	// ParseArgs() reads the command arguments
	// It returns:
	// output file name
	// text the user typed
	// banner name
	// error if something is wrong
	output, text, banner, err := ParseArgs()

	// If something went wrong with the arguments
	if err != nil {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		return // stop the program
	}

	// GenerateASCII() converts the text into ASCII art
	ascii, err := GenerateASCII(text, banner)

	// If there was a problem reading the banner file
	if err != nil {
		fmt.Println(err)
		return
	}

	// Write the ASCII art into the file
	err = WriteToFile(output, ascii)

	// If writing the file failed
	if err != nil {
		fmt.Println(err)
	}
}