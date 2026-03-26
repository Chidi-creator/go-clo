package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)



func main() {
	fmt.Println("Welcome to web verb Video - LCO")
	// PerformGetRequest()
	// PerformPostJSONRequest()
	PerformPostFormRequest()

}

func PerformGetRequest() {
	const myUrl = "http://localhost:8000/get"
	response, err := http.Get(myUrl)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	var responseString strings.Builder

	fmt.Println("The status code is:", response.StatusCode)
	fmt.Println("Content length:", response.ContentLength)

	content, _ := io.ReadAll(response.Body)
	byteCount, _ := responseString.Write(content)

	// fmt.Println(string(content))
	fmt.Println("bytecount is:", byteCount)
	fmt.Println(responseString.String())

}

func PerformPostJSONRequest() {
	const myUrl = "http://localhost:8000/post"

	//fake json payload

	requestBody := strings.NewReader(`
	{
		"coursename" : "Let's go with golang",
		"price" : 0,
		"platform": "Youtube.com"
	}
	`)

	response, err := http.Post(myUrl, "application/json", requestBody)

	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	content, _ := io.ReadAll(response.Body)
	fmt.Println("Status code is", response.Status)
	fmt.Println("Header:", response.Header)
	fmt.Println(string(content))

}

func PerformPostFormRequest() {
	const myUrl = "http://localhost:8000/postform"

	data := url.Values{}

	data.Add("firstname", "chisi")
	data.Add("lastname", "igwe")
	data.Add("email", "chidi@go.dev")

	response, err := http.PostForm(myUrl, data)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	content, _ := io.ReadAll(response.Body)

	fmt.Println(string(content))

}
