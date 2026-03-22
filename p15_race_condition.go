package main

import (
	"fmt"
	"sync"
)

var counter = 0
var mu sync.Mutex

func increment(wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 1000; i++ {

		mu.Lock()   // 🔒 lock
		counter++   // safe update
		mu.Unlock() // 🔓 unlock
	}
}

func main() {

	var wg sync.WaitGroup

	// Run goroutines
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go increment(&wg)
	}

	wg.Wait() // wait for all

	fmt.Println("Final Counter:", counter)
}
