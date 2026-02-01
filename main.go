package main

import (
	"fmt"
	"time"
)

func rateLimiter(maxRequest uint8, duration time.Duration) func() bool {
	var count uint8
	var start time.Time

	return func() bool {
		now := time.Now()

		if now.Sub(start) > duration {
			start = now
			count = 0
		}

		if count < maxRequest {
			count++
			return true
		}

		return false
	}

}

func main() {
	isRequestAllowed := rateLimiter(3, 5*time.Second)

	for i := range 10 {
		if isRequestAllowed() {
			fmt.Printf("Request number (%d) allowed\n", i)
		} else {
			fmt.Printf("Request number (%d) denied\n", i)
		}

		time.Sleep(1 * time.Second)
	}
}
