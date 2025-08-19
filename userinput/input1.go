package main

import ("fmt" 
		"bufio" 
		"os"
	
	)

func main() {
	fmt.Println("This is the input package.")

	Welcome := "Hey Welcome ";
	fmt.Println(Welcome + "to the input package!");

	reader := bufio.NewReader(os.Stdin);
	fmt.Println("Please enter your name: ");

	//comma ok // err ok
	//here input = try and _ catch so we can replace _ with err
	//if we use _ then we are ignoring the error
	//if we use err then we can print the error if it occurs
	input, _ := reader.ReadString('\n')

	fmt.Println("The name of the user is " , input);
	fmt.Printf("The type  of the name is %T", input)
}