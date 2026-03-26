package main

import (
	"fmt"
	"math/rand"

)

func valueSpace(n int){
	fmt.Printf("Dice Value is %v and you can move %v spaces \n", n, n)
}

func main() {
	fmt.Println("Switch and case in golang")



	diceNumber := rand.Intn(6) + 1

	fmt.Println("Value of dice is", diceNumber)

	switch diceNumber {
	case 1:
		valueSpace(1)
	case 2:
		valueSpace(2)
	case 3:
		valueSpace(3)
	case 4:
		valueSpace(4)
	case 5:
		valueSpace(5)
	case 6:
		valueSpace(6)
	default: 
	fmt.Println("wot?")
		
	}
}