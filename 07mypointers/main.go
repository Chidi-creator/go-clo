package main

import "fmt"

type User struct {
	Name  string
	Age   int
	legal bool
}

func (u *User) changeInfo(name string) {

	u.Name = name
}

var x = 10
var p = &x

func main() {
	// fmt.Println("Welcome to a class on pointers")

	// // var ptr *int
	// // fmt.Println("Value of pointer is", ptr)

	// userInfo := User{
	// 	"Chidi", 32, true,
	// } 

	// fmt.Println(userInfo)
	// userInfo.changeInfo("skilo")
	// fmt.Println(userInfo)

	fmt.Println(*p)

}
