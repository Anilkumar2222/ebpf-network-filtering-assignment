# Explanation

## Worker Pool
- 4 goroutines act as workers
- Channel distributes tasks

## Key Points
- `make(chan func(), 10)` → buffered channel
- `for i < 4` → 4 workers
- `range cnp` → consumes tasks

## Why HERE1 was not printed earlier
- No synchronization
- main exits before goroutines run

## Fix
- Use sync.WaitGroup