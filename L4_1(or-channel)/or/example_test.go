package or_test

import (
	"fmt"
	"or-channel/or"
	"time"
)

func ExampleOr() {
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()

	<-or.Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(1*time.Second),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)

	fmt.Printf("done after %v\n", time.Since(start))
}

func ExampleOr_withWorkers() {
	done := make(chan interface{})

	worker := func(id int, done <-chan interface{}) <-chan interface{} {
		workerDone := make(chan interface{})
		go func() {
			defer close(workerDone)
			fmt.Printf("Worker %d started\n", id)

			select {
			case <-time.After(time.Duration(id) * time.Second):
				fmt.Printf("Worker %d finished\n", id)
			case <-done:
				fmt.Printf("Worker %d cancelled\n", id)
			}
		}()
		return workerDone
	}

	<-or.Or(
		worker(1, done),
		worker(2, done),
		worker(3, done),
	)

	fmt.Println("First worker done, stopping others...")
	close(done)

	time.Sleep(100 * time.Millisecond)
}
