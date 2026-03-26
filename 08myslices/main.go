package main

import "fmt"

func main() {
	fruitList := []string{"Tomato", "Peach", "Banana"}


	fruitList = append(fruitList, "Apple", "Orange", "Grapes")

	fmt.Println(fruitList)

	//how to remove values from sloces based on index
	// courses := []string{"reactjs", "javascript", "swift", "python", "ruby"}
	// fmt.Println(courses)

	// index := 2

	// courses = append(courses[:index], courses[index+1:]...)

	// fmt.Println(courses)
}

