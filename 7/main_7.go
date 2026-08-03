package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var messages = map[string][]string{
	"auth":     {"User logged in", "Token expired", "Password reset requested", "2FA verified"},
	"payments": {"Payment processed", "Refund issued", "Card declined", "Subscription renewed"},
	"orders":   {"Order placed", "Order shipped", "Order cancelled", "Order delivered"},
}

type Log struct {
	ServiceName string
	Message     string
	Timestamp   time.Time
}

func getLogs(name string, quit chan struct{}, wg *sync.WaitGroup) <-chan Log {
	ch := make(chan Log)

	go func() {
		defer close(ch)
		defer wg.Done()
		// with one select it could randomly pick a log case even if quit was called
		for {
			// Check quit first before doing any work
			select {
			case <-quit:
				fmt.Printf("[%s] service shutting down...\n", name)
				return
			default:
				// Not quitting, continue
			}

			// Send the log
			select {
			case <-quit:
				fmt.Printf("[%s] service shutting down...\n", name)
				return
			case ch <- Log{
				ServiceName: name,
				Message:     messages[name][rand.Intn(len(messages[name]))],
				Timestamp:   time.Now(),
			}:
				// Successfully sent
			}

			// Sleep but check quit during the sleep
			select {
			case <-quit:
				fmt.Printf("[%s] service shutting down...\n", name)
				return
			case <-time.After(time.Duration(rand.Intn(500)+100) * time.Millisecond):
				// Sleep finished, continue loop
			}
		}
	}()

	return ch
}

func mergeLogs(channels ...<-chan Log) <-chan Log {
	mergedChannel := make(chan Log)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(logChannel <-chan Log) {
			defer wg.Done()
			for log := range logChannel {
				mergedChannel <- log
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(mergedChannel)
	}()

	return mergedChannel
}

func main() {
	quit := make(chan struct{})
	var serviceWg sync.WaitGroup

	serviceWg.Add(3)
	authLogs := getLogs("auth", quit, &serviceWg)
	paymentsLogs := getLogs("payments", quit, &serviceWg)
	ordersLogs := getLogs("orders", quit, &serviceWg)

	mergedLogs := mergeLogs(authLogs, paymentsLogs, ordersLogs)

	done := make(chan struct{})
	go func() {
		for log := range mergedLogs {
			fmt.Printf("[%s] %s - %s\n", log.Timestamp.Format("15:04:05.000"), log.ServiceName, log.Message)
		}
		close(done)
	}()

	time.Sleep(3 * time.Second)

	fmt.Println("\nShutting down all services...")
	close(quit)

	serviceWg.Wait()
	fmt.Println("All services confirmed shutdown.")

	<-done
	fmt.Println("All logs processed. Exiting.")
}
