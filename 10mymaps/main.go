package main

import (
	"fmt"
)

func main() {
	fmt.Println("Maps in golang")

	languages := make(map[string]string)

	languages["JS"] = "JavaScript"
	languages["RB"] = "Ruby"
	languages["PY"] = "Python"

	fmt.Println(languages)
	fmt.Println("Js is short for:", languages["JS"])

	// delete(languages, "RB")
	// fmt.Println(languages)

	//looping through maps
	for key, value := range languages{
		fmt.Printf("the key %v value is %v \n", key, value)
	}

}
