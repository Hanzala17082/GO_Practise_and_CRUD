package main

import (
	"fmt"
	"net/http"
	"sync"
)

var wg sync.WaitGroup //usually they are pointers
var signals = []string{
	"test",
}
var mut sync.Mutex // Mutex to protect shared data

func main() { //Create a channel to communicate between goroutines
	// fmt.Println("Starting main function")
	// go greeter("Hello from greeter 1")
	// greeter("Hello from greeter 2")
	websiteList := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.twitter.com",
		"https://www.linkedin.com",
		"https://www.github.com",
	}
	for _, web := range websiteList {
		go getStatusCode(web)
		wg.Add(1)
	}
	wg.Wait() // Wait for all goroutines to finish
	fmt.Println("signals:", signals)
}

// func greeter(s string) {
// 	for i := 0; i < 5; i++ {
// 		time.Sleep(2 * time.Second)
// 		fmt.Println(s)
// 	}
// }

func getStatusCode(endpoint string) {
	res, err := http.Get(endpoint)
	if err != nil {
		fmt.Println("Error fetching endpoint:", err)
	} else {
		mut.Lock() // Lock the mutex before accessing shared data
		signals = append(signals, endpoint)
		mut.Unlock()

		fmt.Printf("status code is %d for the endpoint %s  : 200 OK  \n", res.StatusCode, endpoint)
	}
	defer wg.Done() // Decrement the WaitGroup counter when the goroutine completes
}
