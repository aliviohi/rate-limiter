# Rate Limiter

A simple fixed window rate limiter implementation in Go using closures.

## Overview

This package provides a lightweight rate limiting mechanism that restricts the number of requests that can be processed within a specified time window. It uses the **Fixed Window** algorithm to control request rates.

## How It Works

The rate limiter uses a **Fixed Window** algorithm:

1. **Time Window**: A fixed duration (e.g., 5 seconds)
2. **Request Counter**: Tracks requests in the current window
3. **Window Reset**: When the time window expires, the counter resets to zero


**Visual Representation:**

```
┌─────────────────┐
│ Request Arrives │
└────────┬────────┘
         │
         ▼
    ┌─────────────────────┐
    │ Is time window      │
    │ expired?            │◄─── Check: now.Sub(start) > duration
    └──────┬──────┬───────┘
           │      │
      Yes  │      │ No
           │      │
           ▼      ▼
    ┌──────────┐ │
    │ Reset    │ │
    │ Window   │ │
    └────┬─────┘ │
         │       │
         └───┬───┘
             │
             ▼
    ┌─────────────────────┐
    │ Is count below      │
    │ max requests?       │◄─── Check: count < maxRequest
    └──────┬──────┬───────┘
           │      │
      Yes  │      │ No
           │      │
           ▼      ▼
    ┌──────────┐ ┌──────────┐
    │ count++  │ │ Return   │
    │ Return   │ │ false    │
    │ true     │ │          │
    │ ✓ ALLOW  │ │ ✗ DENY   │
    └──────────┘ └──────────┘
```

### Algorithm Steps

1. **Check Time Window**: Compare current time with window start time
   - If `now - start > duration`: Reset the window (new time period begins)

2. **Check Request Count**:
   - If `count < maxRequest`: Allow the request and increment counter
   - Otherwise: Deny the request

3. **Return Result**:
   - `true` = Request allowed
   - `false` = Request denied (rate limit exceeded)

## Implementation Details

### Variable Initialization

The rate limiter uses closure variables that maintain state between calls:

- **`count`** (uint8): Initialized to zero value `0`
  - Tracks the number of requests in the current window

- **`start`** (time.Time): Initialized to zero value `0001-01-01 00:00:00 +0000 UTC`
  - Marks the beginning of the current time window
  - On first run, this ancient date ensures the window is always reset initially

- **`duration`**: For example, `5*time.Second` = `5000000000` nanoseconds
  - Go's time.Duration is internally represented in nanoseconds

### Time Window Behavior

When checking if the window has expired using `now.Sub(start)`:

**First Run:**
- `start` is the zero time value (`0001-01-01 00:00:00 UTC`)
- `now` is current time (e.g., `2026-02-01 22:33:26.253085 +0330`)
- `now.Sub(start)` returns a very large number: `~9223372036854775807` nanoseconds
- This is always greater than `duration`, so the window resets immediately

**Subsequent Runs (with 1-second sleep between requests):**
- `now.Sub(start)` returns incrementing values in nanoseconds:
  - Request 1: `~1001156917` ns (≈1.0s)
  - Request 2: `~2002348084` ns (≈2.0s)
  - Request 3: `~3003779792` ns (≈3.0s)
  - Request 4: `~4004961667` ns (≈4.0s)
  - Request 5: `~5006149542` ns (≈5.0s) → Exceeds 5s duration, window resets

## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    // Create a rate limiter: 3 requests per 5 seconds
    isRequestAllowed := rateLimiter(3, 5*time.Second)

    for i := range 10 {
        if isRequestAllowed() {
            fmt.Printf("Request %d: ALLOWED\n", i)
        } else {
            fmt.Printf("Request %d: DENIED\n", i)
        }
        time.Sleep(1 * time.Second)
    }
}
```

### Example Output

```
Request 0: ALLOWED
Request 1: ALLOWED
Request 2: ALLOWED
Request 3: DENIED
Request 4: DENIED
Request 5: ALLOWED   // Window reset after 5 seconds
Request 6: ALLOWED
Request 7: ALLOWED
Request 8: DENIED
Request 9: DENIED
```

### Custom Configuration

```go
// Allow 10 requests per minute
limiter := rateLimiter(10, 60*time.Second)

// Allow 100 requests per hour
limiter := rateLimiter(100, time.Hour)

// Allow 5 requests per 500ms
limiter := rateLimiter(5, 500*time.Millisecond)
```

## Function Signature

```go
func rateLimiter(maxRequest uint8, duration time.Duration) func() bool
```

**Parameters:**
- `maxRequest` (uint8): Maximum number of requests allowed in the time window
- `duration` (time.Duration): Length of the time window

**Returns:**
- A closure function that returns `true` if request is allowed, `false` otherwise

## Time Window Visualization

```
Time:     0s    1s    2s    3s    4s    5s    6s    7s    8s    9s    10s
          |------ Window 1 ------|------ Window 2 ------|
Request:  ✓     ✓     ✓     ✗     ✗     ✓     ✓     ✓     ✗     ✗
Count:    1     2     3     3     3     1     2     3     3     3

Legend: ✓ = Allowed, ✗ = Denied
Config: maxRequest=3, duration=5s
```

## Running the Example

```bash
# Run the program
go run main.go

# Build binary
go build -o rate-limiter

# Run binary
./rate-limiter
```

## License

This is a learning project from the Go Bootcamp.

## Author

github.com/aliviohi
