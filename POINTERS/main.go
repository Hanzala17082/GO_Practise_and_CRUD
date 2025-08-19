package main

import "fmt"

func main() {
	x := 10
	p := &x // p holds the address of x

	fmt.Println("Value of x:", x)
	fmt.Println("Address of x:", p)
	fmt.Println("Value at address p (dereferencing):", *p)

	*p = 20 // modifies the value of x through the pointer
	fmt.Println("New value of x after pointer modification:", x)
}
