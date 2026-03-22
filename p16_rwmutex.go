package main

import (
	"fmt"
	"sync"
	"time"
)

var data = 0

// RWMutex
var rw sync.RWMutex

// Reader function
func reader(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	rw.RLock() // 🔓 multiple readers allowed
	fmt.Println("Reader", id, "reading data:", data)
	time.Sleep(500 * time.Millisecond)
	rw.RUnlock()
}

// Writer function
func writer(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	rw.Lock() // 🔒 only one writer allowed
	data += 10
	fmt.Println("Writer", id, "updated data to:", data)
	time.Sleep(500 * time.Millisecond)
	rw.Unlock()
}

func main() {

	var wg sync.WaitGroup

	// Start readers
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go reader(i, &wg)
	}

	// Start writers
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go writer(i, &wg)
	}

	wg.Wait()
	fmt.Println("Final Data:", data)
}
