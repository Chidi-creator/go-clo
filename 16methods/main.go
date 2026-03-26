package main

import (
	"fmt"
	_ "methods/methods"
)

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStatus() {
	fmt.Println("User status is", u.Status)
}

func main() {
	// fmt.Println("Structs in golang")

	// //no inheritance in golang; no super or parent

	// 	chidi := User{
	// 	"Chidi", "chidi@go.dev", true, 32,
	// }
	// chidi.GetStatus()

	// fmt.Println(chidi)

	// fmt.Printf("The details of chidi are %+v \n", chidi)
	// fmt.Printf("The name is %v and email is %v", chidi.Name, chidi.Email)

	fmt.Println("Testing init functions...")

}
