package earwig

import (
	"bytes"
	"runtime"
	"strconv"
	"sync"
	"testing"
)

// So that Expect needs no t, as in Pest, the running test is found by the id
// of the goroutine. Every subtest runs on a goroutine of its own, so parallel
// tests do not mix.
var (
	defining sync.Map // goroutine id → *group
	active   sync.Map // goroutine id → *state
)

type state struct {
	t *testing.T
	// test is false for the scope of a BeforeAll or AfterAll hook.
	test bool
	mu   sync.Mutex
	lets map[any]any
}

// enter remembers, until t ends, that t runs on this goroutine.
func enter(t *testing.T, test bool) {
	id := goroutineID()
	active.Store(id, &state{t: t, test: test, lets: map[any]any{}})
	t.Cleanup(func() { active.Delete(id) })
}

// running returns the test of this goroutine, or of the goroutine that
// started it. Failing both, it returns the running test when there is exactly
// one, and nil when it cannot tell.
func running() *state {
	if s, ok := active.Load(goroutineID()); ok {
		return s.(*state)
	}
	if s, ok := active.Load(creatorID()); ok {
		return s.(*state)
	}
	var found *state
	for _, s := range active.Range {
		if s := s.(*state); s.test {
			if found != nil {
				return nil
			}
			found = s
		}
	}

	return found
}

func mustRun(name string) *state {
	s := running()
	if s == nil {
		panic(misused("%s is only available inside It, Test or a hook; a goroutine of a parallel test must be started by the test itself", name))
	}

	return s
}

// This returns the *testing.T of the running test, like $this in Pest.
//
// Inside BeforeAll and AfterAll it is the T of the enclosing group.
func This() *testing.T { return mustRun("This").t }

// Let returns a function that gives each test a value of its own. The value
// is built the first time the test asks for it, and tests that run in
// parallel each get their own.
//
//	cart := Let(func() *Cart { return NewCart() })
//
//	It("starts empty", func() {
//		Expect(cart().Items()).ToBeEmpty()
//	})
func Let[T any](build func() T) func() T {
	type slot struct {
		once  sync.Once
		value T
		built bool
	}
	key := new(byte)

	return func() T {
		s := mustRun("a per-test value")
		s.mu.Lock()
		held, ok := s.lets[key].(*slot)
		if !ok {
			held = &slot{}
			s.lets[key] = held
		}
		s.mu.Unlock()
		// Not sync.OnceValue: it panics when build ends the test with t.Fatal.
		held.once.Do(func() { held.value, held.built = build(), true })
		if !held.built {
			// A later use, in AfterEach for example, must not get a zero value.
			fail(s.t, "a value from Let could not be built earlier in this test")
		}

		return held.value
	}
}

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
