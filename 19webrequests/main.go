package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://google.com"

func main() {
	fmt.Println("Webrequests")
	response, err := http.Get(url)
	if err != nil {
		panic(err)
	}

	fmt.Printf("The type of response is %T\n", response)

	defer response.Body.Close()

	data, err := ioutil.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	fmt.Println("Response body is ", string(data))

}
