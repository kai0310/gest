package crash

import (
	"testing"
	"time"
)

func TestCrash(t *testing.T) {
	t.Run("panics", func(t *testing.T) { panic("boom") })
}

func TestParallelCrash(t *testing.T) {
	t.Run("it sleeps", func(t *testing.T) {
		t.Parallel()
		time.Sleep(5 * time.Second)
	})
	t.Run("it panics", func(t *testing.T) {
		t.Parallel()
		time.Sleep(50 * time.Millisecond)
		panic("boom")
	})
}
