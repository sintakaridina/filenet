package instance

import "fmt"

// Acquire returns a release function, or an error if another instance is running.
func Acquire() (func(), error) {
	return acquirePlatform()
}

func AlreadyRunningError() error {
	return fmt.Errorf("FileNet is already running")
}
