package main

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
)		

func main() {
	fmt.Println("this is the conversion video ")

	fmt.Print("Give us your ratings out of 5: ")
	reader := bufio.NewReader(os.Stdin)
	input , _ := reader.ReadString('\n')

	fmt.Println("thanks for your ratings: ", input)

	numRating , err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		fmt.Println("Error converting input to float:", err)
		panic(err)
	}
	fmt.Println(" Added 1 to rating now it  is: ", numRating+1)

}