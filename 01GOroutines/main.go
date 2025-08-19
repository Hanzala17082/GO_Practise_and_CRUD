//goroutines

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// var mu sync.Mutex
// var wg sync.WaitGroup

// func somfunc(num string) {
// 	defer wg.Done()
// 	mu.Lock()
// 	fmt.Println("This is a function")
// 	fmt.Println("The number is:", num)
// 	mu.Unlock()
// }

// func main() {

// 	wg.Add(5)
// 	// defer wg.Wait()   if i write this line, it will not wait for the goroutines to finish before printing "Hello, World!"
// 	// Instead, we call wg.Wait() at the end of the main function.
// 	//and will print hello world before the goroutines finish their execution.
// 	go somfunc("1")
// 	go somfunc("2")
// 	go somfunc("3")
// 	go somfunc("4")
// 	go somfunc("5")
// 	wg.Wait()
// 	fmt.Println("Hello, World!")
// }

//Channels

//taking only one data
// package main

// import (
// 	"fmt"
// 	"sync"
// )

// var mu sync.Mutex
// var wg sync.WaitGroup

// func senddatatothechannel(ch chan string) {
// 	ch <- "data from goroutine "
// }

// func main() {
// 	mainchannel := make(chan string)

// 	//can be done like this
// 	// go func() {
// 	// 	mainchannel <- " data from goroutine"
// 	// }()
// 	go senddatatothechannel(mainchannel)
// 	message := <-mainchannel
// 	fmt.Println("Received:", message)

// }

//taking multiple data

// package main

// import (
// 	"fmt"
// )

// func sendData(ch chan string) {
// 	ch <- "message 1"
// 	ch <- "message 2"
// 	ch <- "message 3"
// 	ch <- "message 4"
// 	close(ch) // signal that no more values will be sent
// }

// func main() {
// 	mainchannel := make(chan string)

// 	go sendData(mainchannel)

// 	// receive until channel is closed
// 	for msg := range mainchannel {
// 		fmt.Println("Received:", msg)
// 	}
//}
//taking data ofdifferent types through any

// package main

// import (
// 	"fmt"
// )

// func sendData(ch chan any) {
// 	ch <- "message 1"
// 	ch <- "message 2"
// 	ch <- "message 3"
// 	ch <- 2
// 	ch <- 3.14
// 	ch <- true
// 	ch <- []int{1, 2, 3}
// 	ch <- map[string]int{"one": 1, "two": 2}
// 	ch <- struct{}{} // sending an empty struct
// 	ch <- nil        // sending a nil value
// 	ch <- []string{"a", "b", "c"}
// 	close(ch) // signal that no more values will be sent
// }

// func main() {
// 	mainchannel := make(chan any)

// 	go sendData(mainchannel)

// 	// receive until channel is closed
// 	for msg := range mainchannel {
// 		fmt.Println("Received:", msg)
// 	}
// }

//making two channels and sending data to them

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// var mu sync.Mutex
// var wg sync.WaitGroup

// func senddatatothechannel1(ch chan string) {
// 	ch <- "data from goroutine 1"
// 	close(ch) // close the channel to signal no more data will be sent
// }

// func senddatatothechannel2(ch chan string) {
// 	ch <- "data from goroutine 2"
// 	close(ch) // close the channel to signal no more data will be sent
// }

// func main() {
// 	mainchannel := make(chan string)
// 	mainchannel2 := make(chan string)

// 	go senddatatothechannel1(mainchannel)
// 	message := <-mainchannel

// 	fmt.Println("Received:", message)

// 	go senddatatothechannel2(mainchannel2)
// 	message1 := <-mainchannel2
// 	fmt.Println("Received:", message1)

// }

//making one channels and sending data to it from multiple goroutines

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// var mu sync.Mutex
// var wg sync.WaitGroup

// func senddatatothechannel1(ch chan string) {
// 	ch <- "data from goroutine 1"
// }

// func senddatatothechannel2(ch chan string) {
// 	ch <- "data from goroutine 2"
// }

// func main() {
// 	mainchannel := make(chan string)

// 	go senddatatothechannel1(mainchannel)
// 	go senddatatothechannel2(mainchannel)

// 	// read both messages
// 	fmt.Println("Received:", <-mainchannel)
// 	fmt.Println("Received:", <-mainchannel)

// 	close(mainchannel) // close after all sends are done
// }

//SELECT

// taking data from different channels through select

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// var mu sync.Mutex
// var wg sync.WaitGroup

// func senddatatotherchannel1(ch chan string) {
// 	ch <- "data from goroutine 1"
// }

// func senddatatotherchannel2(ch chan string) {
// 	ch <- "data from goroutine 2"
// }

// func main() {

// 	var mainchannel = make(chan string)
// 	var mainchannel1 = make(chan string)

// 	go senddatatotherchannel1(mainchannel)
// 	go senddatatotherchannel2(mainchannel1)
// 	select {
// 	case messagefromchanel1 := <-mainchannel:
// 		fmt.Println("Msg from channel 1 ", messagefromchanel1)

// 	case messagefromchanel2 := <-mainchannel1:
// 		fmt.Println("Msg from channel 1 ", messagefromchanel2)
// 	}

// }

//taking data from same channel in different go routines

//IN this code I  have two goroutines (senddatatotherchannel1 and senddatatotherchannel2) both sending to the same channel — that part is correct.
// package main

// import (
// 	"fmt"
// 	"sync"
// )

// var mu sync.Mutex
// var wg sync.WaitGroup

// func senddatatotherchannel1(ch chan string) {
// 	ch <- "data from goroutine 1"
// }

// func senddatatotherchannel2(ch chan string) {
// 	ch <- "data from goroutine 2"
// }

// func main() {

// 	var mainchannel = make(chan string)

// 	go senddatatotherchannel1(mainchannel)
// 	go senddatatotherchannel2(mainchannel)

// 	select {
// 	case messagefromchanel1 := <-mainchannel:
// 		fmt.Println("Recieved ", messagefromchanel1)

// 	}

// }

// for select loop pattern
// package main

// import (
// 	"fmt"
// )

// func main() {
// 	mychannel := make(chan string, 3)
// 	chars := []string{"a", "b", "c"}

// 	// Send values to the channel
// 	for _, s := range chars {
// 		// mychannel <- s
// 		select {
// 		case mychannel <- s:
// 		}
// 	}
// 	close(mychannel) // close channel after sending

// 	// Receive from the channel
// 	for result := range mychannel {
// 		fmt.Println("result:", result)
// 	}
// }

// For default loop pattern

//this code is the reason we need done as it will not stop until time is completed and
//it is infinetly running loop

// package main
// import (
// 	"fmt"
// 	"time"
// )

// func main() {
// 	go func() {
// 		for {
// 			select {
// 			default:
// 				fmt.Println("Doing work")
// 			}
// 		}
// 	}()
// 	time.Sleep(2 * time.Second)
// }

//using done channel

// package main

// import (
// 	"fmt"
// 	"time"
// )

// func dowork(done <-chan bool) {
// 	for {
// 		select {
// 		case <-done:
// 			return
// 		default:
// 			fmt.Println("Doing work")
// 		}
// 	}
// }
// func main() {
// 	done := make(chan bool)
// 	go dowork(done)
// 	done <- true
// 	time.Sleep(3 * time.Second)
// }

package main

import (
	"fmt"
	"time"
)

// worker using a custom done channel
func workerWithDone(id int, done <-chan bool) {
	for {
		select {
		case <-done:
			fmt.Printf("Worker %d stopped\n", id)
			return
		default:
			fmt.Printf("Worker %d working...\n", id)
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func main() {
	done := make(chan bool)

	// start 3 workers
	for i := 1; i <= 3; i++ {
		go workerWithDone(i, done)
	}

	time.Sleep(2 * time.Second)
	close(done) // must manually close to stop workers
	time.Sleep(1 * time.Second)
}
