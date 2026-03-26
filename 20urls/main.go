package main

import (
	"fmt"
	"net/url"
)

const myUrl = "https://lco.dev:3000/learn?coursename=reactjs&paymentid=739hd0jd"

func main() {
	fmt.Println(("Welcome to urls in golang"))
	fmt.Println(myUrl)

	result, _ := url.Parse(myUrl)

	// fmt.Println(result.Scheme)
	// fmt.Println(result.Path)
	fmt.Println(result.RawQuery)
	// fmt.Println(result.Port())
	// fmt.Println(result.Host) 


	qparams := result.Query()

	fmt.Printf("The value of the queries %v \n", qparams)
	fmt.Println(qparams["coursename"])

	partsofUrl := &url.URL{
		Scheme: "https",
		Host: "lco.dev",
		Path: "/tutcss",
		RawPath: "user=hitesh",
	}

	partsofUrl.Scheme = "http"

fmt.Println(partsofUrl)

	
}
