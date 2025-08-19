// package main

// import (
// 	"fmt"
// 	"net/http"
// )

// const url = "https://lco.dev"

// func main() {
// 	fmt.Println("This is the main function of the web request package.")

// 	response, err := http.Get(url)

// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Println("Response Status Code:", response.StatusCode)
// 	fmt.Printf("Response type is %T\n", response)

// 	response.Body.Close() // Close the response body to free resources

// }

package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Define the route and handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "🌐 Hello from Go on port 8080!")
	})

	// Start the server on localhost:8080
	fmt.Println("🚀 Server started at http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
