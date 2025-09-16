package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	go func(ctx context.Context) {
		i := 1
		for {
			select {
			case <-ctx.Done():
				fmt.Println("exitByTimeout:", ctx.Err())
				return
			default:
				fmt.Println("exitByTimeout: work", i)
				i++
				time.Sleep(300 * time.Millisecond)
			}
		}
	}(ctx)

	time.Sleep(2 * time.Second)
	fmt.Println("main done")

}
