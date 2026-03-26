package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Chidi-creator/mongoApi/router"
)

func main() {
	fmt.Println("Welcome to mongo api")
	r := router.Router()
	fmt.Println("Server is getting started...")
	log.Fatal(http.ListenAndServe(":4000", r))
		fmt.Println("listening at port 4000")

}
