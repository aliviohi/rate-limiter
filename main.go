package main

import (
	"fmt"
	"time"
)

const (
	MaxRequest = 3
	Duration   = 5 * time.Second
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
	// بهتر هست ورودیتو به اینصورت تعریف کنی
	// duration := 5*time.Second 
	// بعدش بیای این و به عنوان آرگومان بزاری
	// چه خوبه مقادیر ثابت رو به صورت const تعریف کنی . من بالاتر اضافه کردم
	isRequestAllowed := rateLimiter(3, 5*time.Second)
	//isRequestAllowed اسم خوبیه

	for i := range 10 {
		if isRequestAllowed() {
			fmt.Printf("Request number (%d) allowed\n", i)
		} else {
			fmt.Printf("Request number (%d) denied\n", i)
		}

		time.Sleep(1 * time.Second)
	}
}
