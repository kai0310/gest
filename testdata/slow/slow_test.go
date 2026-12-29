package slow

import (
	"os"
	"strconv"
	"testing"
	"time"
)

// TestSlow tells in a file that it started, and waits to be stopped.
func TestSlow(t *testing.T) {
	if path := os.Getenv("EARWIG_STARTED"); path != "" {
		if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(15 * time.Second)
}
