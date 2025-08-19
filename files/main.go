package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("This is for the Files Practise!")
	content := "This is the content of the file."

	file, err := os.Create("./myfile.txt")
	checkerr(err)

	length, err := io.WriteString(file, content)
	checkerr(err)

	fmt.Printf("Length of the file is: %v\n", length)
	defer file.Close()
	readFile("./myfile.txt")

}

func readFile(filename string) {
	databyte, err := ioutil.ReadFile(filename)
	checkerr(err)
	fmt.Println("Data in the file is: ", string(databyte))
}

func checkerr(err error) {
	if err != nil {
		panic(err)
	}
}
