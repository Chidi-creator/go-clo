package main

import (
	"fmt"
	"net/http"
	"sync"
)

var whitelist = []string{
	"https://google.com",
	"https://youtube.com",
	"https://github.com",
	"https://fb.com",
}

var signals = []string{"test"}

var wg sync.WaitGroup
var mut sync.Mutex

func main() {

	for _, web := range whitelist {
		go getStatusCode(web)
		wg.Add(1)
	}

	wg.Wait()
}

func getStatusCode(endpoint string) {
	defer wg.Done()
	res, err := http.Get(endpoint)
	if err != nil {
		fmt.Println("OOPS with the endpoint")
	}
	mut.Lock()
	signals = append(signals, endpoint)
	mut.Unlock()
	fmt.Printf("%v is the status code for %v \n", res.StatusCode, endpoint)
}
