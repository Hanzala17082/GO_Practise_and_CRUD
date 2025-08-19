package main

import "fmt"

// globally accessible variables nolylike this
var age1 int = 251
var name1 string = "Hanzala1"

func main() {
	// This is a placeholder for the variables package main function.
	// You can add your code here to work with variables.
	fmt.Println("This is the variables package main function.")

	//initializing variables old way
	var username string = "MUHAMMAD"
	var Age int = 25

	// initializing variables new way
	name := "Hanzala"
	age := 22.32435435345

	//printing variables of the old way
	fmt.Println("Username:", username)
	fmt.Println("Age:", Age)

	//printing variables of the new way
	fmt.Println("Name:", name)
	fmt.Println("age:", age)

	// printing with  new format
	fmt.Printf("Name: %s, the type of variable is %T\n", name, name)
	fmt.Printf("Age: %d, the type of variable is %T\n", age, age)
	fmt.Printf("Username: %s, the type of variable is %T\n", username, username)
	fmt.Printf("Age: %d, the type of variable is %T\n", Age, Age)
}
