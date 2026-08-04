package main

import "fmt"

type CustomWaitGroup struct {
	add  chan int
	wait chan chan struct{}
}

func NewCustomWaitGroup() *CustomWaitGroup {
	wg := &CustomWaitGroup{
		add:  make(chan int),
		wait: make(chan chan struct{}),
	}

	go func() {
		counter := 0
		var waiters []chan struct{}

		for {
			select {
			case n := <-wg.add:
				counter += n

				if counter == 0 {
					for _, w := range waiters {
						close(w)
					}
					waiters = nil
				}

			case w := <-wg.wait:
				if counter == 0 {
					close(w)
				} else {
					waiters = append(waiters, w)
				}
			}
		}
	}()

	return wg
}

func (wg *CustomWaitGroup) Add(n int) {
	wg.add <- n
}

func (wg *CustomWaitGroup) Done() {
	wg.add <- -1
}

func (wg *CustomWaitGroup) Wait() {
	done := make(chan struct{})
	wg.wait <- done
	<-done
}

func main() {
	wg := NewCustomWaitGroup()

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Worker %d: working...\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("All workers done!")
}
