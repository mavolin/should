package should

import (
	"errors"
	"fmt"

	"github.com/google/go-cmp/cmp"
)

// Panic asserts that f panics with the given value.
//
// If the assertion succeeds, true is returned; otherwise, false.
func Panic(t TI, f func(), want any) bool {
	t.Helper()

	if want == nil {
		panic("should.Panic: want `nil`, but panicking with a nil value is not possible")
	}

	got := recoverPanic(f)

	if got == nil {
		t.Error("function did not panic")
		return false
	} else if diff := cmp.Diff(want, got); diff != "" {
		comparisonError(t, "Panic", "recover() != {{Arg2}}", diff)
		return false
	}
	return true
}

// PanicWithError asserts that f panics and [errors.Is] for recover and want returns true.
//
// If the assertion succeeds, true is returned; otherwise, false.
func PanicWithError(t TI, f func(), want error) bool {
	t.Helper()

	if want == nil {
		panic("should.PanicWithError: want `nil`, but panicking with a nil value is not possible")
	}

	got := recoverPanic(f)

	if got == nil {
		t.Error("function did not panic")
		return false
	}

	gotErr, _ := got.(error)
	if gotErr == nil {
		comparisonError(t, "Panic", "recover() is not an error", cmp.Diff(want, got))
		return false
	} else if !errors.Is(gotErr, want) {
		comparisonError(t, "Panic", "errors.Is(recover(), {{Arg2}}) == false", cmp.Diff(want, gotErr))
		return false
	}
	return true
}

// PanicWithMessage asserts that f panics with the given message.
// A message is the result of fmt.Sprint(recover()).
//
// If the assertion succeeds, true is returned; otherwise, false.
func PanicWithMessage(t TI, f func(), wantMessage string) bool {
	t.Helper()

	got := recoverPanic(f)
	if got == nil {
		t.Error("function did not panic")
		return false
	} else if diff := cmp.Diff(wantMessage, fmt.Sprint(got)); diff != "" {
		comparisonError(t, "Panic", "fmt.Sprint(recover()) != {{Arg2}}", diff)
		return false
	}
	return true
}

func recoverPanic(f func()) any {
	var got any
	func() {
		defer func() { got = recover() }()
		f()
	}()
	return got
}
