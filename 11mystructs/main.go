package main

import "fmt"

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func main() {
	fmt.Println("Structs in golang")

	//no inheritance in golang; no super or parent

		chidi := User{
		"Chidi", "chidi@go.dev", true, 32,
	}



	fmt.Println(chidi)

	fmt.Printf("The details of chidi are %+v \n", chidi)
	fmt.Printf("The name is %v and email is %v", chidi.Name, chidi.Email)


}
