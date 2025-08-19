package main

import (
	"fmt"
)

func main() {
	fmt.Println("This is for the structs Practise!")
	hanzala := User{"Hanzala", "1@mail.com ", 25, true}
	fmt.Printf("the user details are: %+v\n", hanzala)
	fmt.Printf("Name: %v, Email: %v, Age: %v, Status: %v\n", hanzala.Name, hanzala.Email, hanzala.Age, hanzala.Status)
	hanzala.GetStatus()
}

type User struct {
	Name   string
	Email  string
	Age    int
	Status bool
}

func (u User) GetStatus() {
	fmt.Println("Getting user status...", u.Status)
}
