package main

import (
	"fmt"
	"time"
)

func main() {
	go func() {
		i := 0
		for i < 5 {
			fmt.Println("exitByCondition", i)
			i++
			time.Sleep(200 * time.Millisecond)
		}
		fmt.Println("exitByCondition: finished")
	}()

	time.Sleep(2 * time.Second)
	fmt.Println("main done")

}
