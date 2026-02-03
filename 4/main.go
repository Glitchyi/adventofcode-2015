package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"sync"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan int, 1)

	semaphore := make(chan struct{}, 1000)

	var wg sync.WaitGroup

	number := 0

	input := "iwrupvqb"

	go func() {
		for res := range result {
			fmt.Printf("Found result: %d\n", res)
			cancel()
		}
	}()

	outerLoop:
	for {
		select {
		case <-ctx.Done():
			break outerLoop
		default:
		}

		wg.Add(1)
		semaphore <- struct{}{}

		go performTask(ctx, fmt.Sprint(input,number),number, result, &wg, semaphore)
		number++
	}
	wg.Wait()
	close(result)
}

func performTask(ctx context.Context, input string, number int ,  result chan<- int, wg *sync.WaitGroup, sema <-chan struct{}) {
	defer wg.Done()
	defer func() { <-sema }()
	hash := md5.New()
	io.WriteString(hash, input)
	if checkAcceptance(hash.Sum(nil)) {
		select {
		case result <- number:
		case <-ctx.Done():
		}
	}
}

func checkAcceptance(hash []byte) bool {
	return strings.HasPrefix(hex.EncodeToString(hash), "000000")
}
