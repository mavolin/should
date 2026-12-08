package should

import (
	"errors"

	"github.com/google/go-cmp/cmp"
)

// NoError asserts that the given error is nil.
//
// If the assertion succeeds, true is returned; otherwise, false.
func NoError(t TI, got error) bool {
	t.Helper()

	if got != nil {
		comparisonError(t, "NoError", "{{Arg1}} != nil", got.Error())
		return false
	}
	return true
}

// Error asserts that errors.Is(got, want) returns true.
//
// If the assertion succeeds, true is returned; otherwise, false.
func Error(t TI, got, want error) bool {
	t.Helper()

	switch {
	case got == nil && want != nil:
		comparisonError(t, "Error", "{{Arg1}} == nil", "")
		return false
	case got != nil && want == nil:
		comparisonError(t, "Error", "{{Arg1}} != nil", got.Error())
		return false
	case !errors.Is(got, want):
		comparisonError(t, "Error", "{{Arg1}} != {{Arg2}}", cmp.Diff(want, got))
		return false
	default:
		return true
	}
}

// ErrorMessage asserts that the given error is not nil and that its message is equal to the given message.
//
// If the assertion succeeds, true is returned; otherwise, false.
func ErrorMessage(t TI, got error, wantMessage string) bool {
	t.Helper()

	switch {
	case got == nil:
		comparisonError(t, "ErrorMessage", "{{Arg1}} == nil", "")
		return false
	case got.Error() != wantMessage:
		comparisonError(t, "ErrorMessage", "{{Arg1}}.Error() != {{Arg2}}", cmp.Diff(wantMessage, got.Error()))
		return false
	default:
		return true
	}
}
