# Test Helpers

## Table of Contents

- [Marking Helpers with `t.Helper()`](#marking-helpers-with-thelper)
- [Test Timeout Guard](#test-timeout-guard)

## Marking Helpers with `t.Helper()`

Always call `t.Helper()` on line 1 of every test helper so failures report the caller's file and line number. Use `t.Cleanup(...)` for teardown, `t.TempDir()` for scratch files, `t.Chdir(...)` for directory changes, and `t.Setenv(...)` for environment variables.

## Test Timeout Guard

For tests that may hang on unbuffered channels or external I/O, use a bounded timeout helper (or prefer `testing/synctest` for deterministic concurrency tests):

```go
func testWithTimeout(t *testing.T, timeout time.Duration) {
	t.Helper()

	done := make(chan struct{})
	t.Cleanup(func() {
		close(done)
	})

	var pc [1]uintptr
	n := runtime.Callers(2, pc[:])
	line, funcName := "", ""
	if n > 0 {
		frames := runtime.CallersFrames(pc[:])
		frame, _ := frames.Next()
		line = frame.File + ":" + strconv.Itoa(frame.Line)
		funcName = frame.Function
	}

	timer := time.NewTimer(timeout)
	go func() {
		defer timer.Stop()
		select {
		case <-done:
		case <-timer.C:
			panic(fmt.Sprintf("%s: test timed out after %v\n%s", funcName, timeout, line))
		}
	}()
}

// Usage
func TestLongRunningOperation(t *testing.T) {
	testWithTimeout(t, 2*time.Second)
	_ = LongRunningOperation()
}
```
