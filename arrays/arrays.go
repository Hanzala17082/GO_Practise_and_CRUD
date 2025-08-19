package main

import (
	"fmt"
)

func main() {
	fmt.Println("WELCOME TO ARRAY")

	var arraylist [5] string 
	arraylist[0] = "apple"
	arraylist[1] = "banana"
	arraylist[2] = "cherry"
	arraylist[4] = "elderberry"

	fmt.Println("Array elements are:", arraylist)
	fmt.Println("Length of the array is:", len(arraylist))
	fmt.Println("Capacity of the array is:", cap(arraylist))
	fmt.Println("First element is:", arraylist[0])
	fmt.Println("Last element is:", arraylist[len(arraylist)-1])
	fmt.Println("Array type is:", fmt.Sprintf("%T", arraylist))	


}