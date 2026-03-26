package main

import "fmt"

func main() {
	fmt.Println("If else in golang")

	loginCount := 10 
	var result string

	if loginCount < 10{
		result = "Regular User"
	}else if loginCount > 10{
		result = "watch out"
	}else{
		result = "exactly 10 login count"
	}

	fmt.Println(result)

	if 9%2 == 0 {
		fmt.Println("number is even")
	} else {
		fmt.Println("number is odd")

	}
}
