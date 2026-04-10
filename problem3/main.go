package main

import (
	"fmt"
	"sync"
)

/* Why HERE1 was not printed earlier
- No synchronization
- main exits before goroutines run

    Fix
- Use sync.WaitGroup
- WaitGroup are used to wait untill all go routine task are completed  */

func main() {
	cnp := make(chan func(), 10)

	var wg sync.WaitGroup
	wg.Add(1)

	for i := 0; i < 4; i++ {
		go func() {
			for f := range cnp {
				f()
			}
		}()
	}

	cnp <- func() {
		fmt.Println("HERE1")
		wg.Done()
	}

	fmt.Println("Hello")

	wg.Wait()
}
