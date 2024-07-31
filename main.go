package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) != 1 {
		fmt.Println("you have to write one argument")
		return
	}

	// this is just to read the standard.txt file and check for the error
	file, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	// Split the file contents into individual lines
	lines := strings.Split(string(file), "\n")

	var table [][]string
	cou := 0
	// Iterate over the lines in the file, starting from the second line (index 1)
	for i := 1; i < len(lines); i++ {
		if cou < len(lines) {
			table = append(table, []string{})
		}
		// append 8 lines from the file to the current row in the table
		for l := 0; l < 8; l++ {
			table[cou] = append(table[cou], lines[i])
			// we add i++ to skip the line after the standard ascii charachter
			i++
		}
		cou++
	}

	input := args[0]

	inputsplit := strings.Split(input, "\\n")
	// check for invalid characters
	for _, str := range inputsplit {
		for _, char := range str {
			if int(char) > 126 || int(char) < 32 {
				fmt.Println("invalid input")
				return
			}
		}
	}
	if allnewline(inputsplit) {
		inputsplit = inputsplit[:len(inputsplit)-1]
	}
	// this is just to print the table ascii-art
	for _, str := range inputsplit {
		if len(str) == 0 {
			fmt.Println()
			continue
		}
		for i := 0; i < 8; i++ {
			for _, char := range str {
				fmt.Print(table[int(char)-32][i])
			}
			fmt.Println()
		}
	}
}

func allnewline(str []string) bool {
	for i := 0; i <= len(str)-1; i++ {
		if str[i] != "" {
			return false
		}
	}
	return true
}
