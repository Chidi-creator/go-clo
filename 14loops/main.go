package main

import "fmt"

func main() {
	fmt.Println("Welcome to loops in golang")

	days := []string{"Sunday", "Tuesday", "Wednesday", "Friday", "Saturday"}

	for index, value := range days{
		fmt.Printf("The index is %v and the value is %v \n", index, value)

	}

}