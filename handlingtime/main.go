package main

import (
	"fmt"
	"time"
)
func main() {
	fmt.Println("This is the time handling")
	presentTime := time.Now()
	fmt.Println("Current time is: ", presentTime)
	fmt.Println("Current time in UTC is: ", presentTime.UTC())
	fmt.Println("Current time in Local is: ", presentTime.Local())
	fmt.Println("Current time in Unix is: ", presentTime.Unix())
	fmt.Println("Current time in UnixNano is: ", presentTime.UnixNano())
	fmt.Println("Current time in RFC3339 is: ", presentTime.Format(time.RFC3339))
	fmt.Println("Current time in RFC1123 is: ", presentTime.Format(time.RFC1123))
	fmt.Println("Current time in RFC822 is: ", presentTime.Format(time.RFC822))
	fmt.Println("Current time in Custom format is: ", presentTime.Format("01-02-2006 15:04:05 Monday"))

	createTime := time.Date(2023, time.September , 10, 23, 23, 0, 0, time.UTC)
	fmt.Println("Created time is: ", createTime)
}

