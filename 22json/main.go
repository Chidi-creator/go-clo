package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"courseName"`
	Price    int
	Platform string
	Password string `json:"-"`
	Tags     []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("Welcome to json handling in golang")
	// EncodeJson()
	decodeJson()

}

func EncodeJson() {
	lcoCourses := []course{
		{"ReactJs Bootcamp", 299, "Youtube.com", "abc123", []string{"web-dev", "js"}},
		{"MERN Bootcamp", 199, "Youtube.com", "bcd123", []string{"full-stack", "js"}},
		{"Angular Bootcamp", 299, "Youtube.com", "hit123", nil},
	}

	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t")

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s \n", finalJson)
}

func decodeJson() {
	josnDataFromWeb := []byte(
		`
		      {
                "courseName": "ReactJs Bootcamp",
                "Price": 299,
                "Platform": "Youtube.com",
                "Password": "abc123",
                "tags": [ "web-dev", "js"]
        }
		`)

	var lcoCourse course

	jsonValid := json.Valid(josnDataFromWeb)

	json.Unmarshal(josnDataFromWeb, &lcoCourse)

	if jsonValid {
		fmt.Printf("%#v \n", lcoCourse)
	} else {
		fmt.Println("Invalid JSON format")
	}

}
