package main

import "fmt"

func main() {
	fmt.Println("Welcome to functions in golang")

	result, meMessage := adder(3,4,5,9)

	fmt.Println(result, meMessage)
}



func adder (values ...int) (int, string){
	total := 0

	for _, v := range values{
		total += v

	}

	return total, "My pro adder"
}