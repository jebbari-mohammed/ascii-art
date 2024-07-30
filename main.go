package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	args := os.Args[1:]
	if len(args) != 1 {
		log.Fatal("you have to write one argument")
	}

	// this is just to read the standard.txt file and check for the error
	file, err := os.ReadFile("standard.txt")
	if err != nil {
		log.Fatal(err)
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
	// this code just to avoid "\n" after 
	if len(input)/2 == len(inputsplit)-1 && len(inputsplit[0]) == 0 && len(inputsplit[len(inputsplit)-1]) == 0 {
		for i := 0; i < len(input)/2; i++ {
			fmt.Println()
		}
		return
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
