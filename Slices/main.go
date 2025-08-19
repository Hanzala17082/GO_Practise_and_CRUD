package main

import (
	"fmt"
)

func main() {
	fmt.Println("This is the Slices practise.")
	var Slicelist = []string{"apple", "banana", "cherry", "date", "elderberry"}
	fmt.Println("Slice elements are:", Slicelist)
	fmt.Printf("The data type of this slice is %T\n", Slicelist)
	fmt.Println("Length of the slice is:", len(Slicelist))
	fmt.Println("Capacity of the slice is:", cap(Slicelist))
	fmt.Println("First element is:", Slicelist[0])
	fmt.Println("Last element is:", Slicelist[len(Slicelist)-1])
	fmt.Println("Slice type is:", fmt.Sprintf("%T", Slicelist))

	// Appending elements to the slice
	Slicelist = append(Slicelist, "fig", "grape")
	fmt.Println("After appending, the slice elements are:", Slicelist)
	fmt.Println("Length of the slice is:", len(Slicelist))
	fmt.Println("Capacity of the slice is:", cap(Slicelist))
	fmt.Println("First element is:", Slicelist[0])
	fmt.Println("Last element is:", Slicelist[len(Slicelist)-1])
	fmt.Println("Slice type is:", fmt.Sprintf("%T", Slicelist))

	// priting differently
	fmt.Println("Slice elements are:", Slicelist[1:])
}
