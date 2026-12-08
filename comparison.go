package should

import (
	"runtime"
	"strings"

	"github.com/google/go-cmp/cmp"
)

// Equal asserts that the given values are equal.
//
// The comparison may be customized by passing in options.
//
// If the assertion succeeds, true is returned; otherwise, false.
func Equal[T any](t TI, got, want T, opts ...cmp.Option) bool {
	t.Helper()

	if diff := cmp.Diff(want, got, opts...); diff != "" {
		comparisonError(t, "Equal", "{{Arg1}} != {{Arg2}}", diff)
		return false
	}
	return true
}

// NotEqual asserts that the given values are not equal.
//
// The comparison may be customized by passing in options.
//
// If the assertion succeeds, true is returned; otherwise, false.
func NotEqual[T any](t TI, got, dontWant T, opts ...cmp.Option) bool {
	t.Helper()

	if cmp.Equal(dontWant, got, opts...) {
		comparisonError(t, "NotEqual", "{{Arg1}} == {{Arg2}}", "")
		return false
	}
	return true
}

// comparisonError reports an error to t.
//
// Message may contain the placeholders "{{Arg1}}", "{{Arg2}}", and "{{TypeParam}}".
// Message and extra are concatenated with a newline.
func comparisonError(t TI, assertionName, message, extra string) {
	t.Helper()

	const arg1Idx, arg2Idx, typeParamIdx = 1, 3, 5
	replacements := []string{
		"{{Arg1}}", "got",
		"{{Arg2}}", "want",
		"{{TypeParam}}", "want",
	}

	defer func() {
		fullMessage := strings.NewReplacer(replacements...).Replace(message)
		if extra != "" {
			fullMessage += "\n" + extra
		}
		t.Error(fullMessage)
	}()

	_, file, ln, ok := runtime.Caller(2)
	if !ok {
		return
	}

	code := codeStartingAtLine(file, ln)
	fset, call := parseAssertion(code, assertionName)

	if call == nil {
		return
	}

	if len(call.Args) > 1 {
		replacements[arg1Idx] = astNodeToString(fset, code, call.Args[1])
	}
	if len(call.Args) > 2 {
		replacements[arg2Idx] = astNodeToString(fset, code, call.Args[2])
	}

	_ = typeParamIdx
}
