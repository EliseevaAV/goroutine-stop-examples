package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	go func(ctx context.Context) {
		i := 1
		for {
			select {
			case <-ctx.Done():
				fmt.Println("exitByContext: go cancel signal")
				return
			default:
				fmt.Println("exitByContext: work", i)
				i++
				time.Sleep(200 * time.Millisecond)
			}
		}

	}(ctx)

	time.Sleep(1 * time.Second)
	cancel()
	time.Sleep(200 * time.Millisecond)
	fmt.Println("main.done")

}
