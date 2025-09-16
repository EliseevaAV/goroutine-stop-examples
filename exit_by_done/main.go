package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan struct{})
	go func() {
		i := 1
		for {
			select {
			case <-done:
				fmt.Println("exitByDone: received done")
				return
			default:
				fmt.Println("exitByDone: working", i)
				i++
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	time.Sleep(1 * time.Second)
	close(done)
	time.Sleep(200 * time.Millisecond)
	fmt.Println("main done")
}
