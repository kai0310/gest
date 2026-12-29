package earwig

import (
	"bytes"
	"runtime"
	"strconv"
)

func goroutineID() uint64 {
	var buf [64]byte

	return parseID(buf[:runtime.Stack(buf[:], false)], "goroutine ")
}

// creatorID returns the id of the goroutine that started this one, read from
// the "created by … in goroutine 7" line that ends a stack trace.
func creatorID() uint64 {
	buf := make([]byte, 4096)
	for {
		n := runtime.Stack(buf, false)
		if n < len(buf) {
			at := bytes.LastIndex(buf[:n], []byte("\ncreated by "))
			if at < 0 {
				return 0
			}

			return parseID(buf[at:n], " in goroutine ")
		}
		buf = make([]byte, 2*len(buf))
	}
}

func parseID(stack []byte, before string) uint64 {
	_, rest, _ := bytes.Cut(stack, []byte(before))
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	id, _ := strconv.ParseUint(string(rest[:end]), 10, 64)

	return id
}
