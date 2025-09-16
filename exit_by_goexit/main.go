package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	go func() {
		defer fmt.Println("exitByGoexit: deferred runs before goroutine exit")
		for i := 0; i < 5; i++ {
			fmt.Println("exitByGoexit:", i)
			if i == 2 {
				fmt.Println("exitByGoexit: calling rutime.Goexit()")
				runtime.Goexit()
			}
			time.Sleep(200 * time.Millisecond)
		}
		fmt.Println("exitByGoexit: loop finished")
	}()

	time.Sleep(1 * time.Second)
	fmt.Println("main done")
}
