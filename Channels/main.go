package main

import (
	"fmt"
)

func main() {
	fmt.Println("CHANNELS ")

	myChannel := make(chan int)
	myChannel <- 1

	fmt.Println("Value sent to channel:", <-myChannel)

}
