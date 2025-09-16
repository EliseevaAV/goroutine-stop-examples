package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)

	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i
			fmt.Println("writer: sent", i)
			time.Sleep(200 * time.Millisecond)
		}
		close(ch)
		fmt.Println("writer: close channel")
	}()

	for v := range ch {
		fmt.Println("reader: received", v)
	}
	fmt.Println("reader: channel exhausted, exit")
	time.Sleep(200 * time.Millisecond)
}
