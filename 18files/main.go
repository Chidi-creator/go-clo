package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Welcome to files in golang")
	content := "This needs to go in a file -LearnCodeOnline.in"

	file, err := os.Create("./myicogofiele.txt")
	checkNilError(err)

	length, err := io.WriteString(file, content)
	checkNilError(err)

	fmt.Println("The length is: ", length)

	defer file.Close()
	readFile("./myicogofiele.txt")
}

func readFile(filename string) {
	data, err := os.ReadFile(filename)
	checkNilError(err)

	fmt.Println("data in file is", string(data))

}

func checkNilError(err error) {
	if err != nil {
		panic(err)
	}
}
