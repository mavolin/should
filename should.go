// Package should provides assertion functions for testing.
package should

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"regexp"
	"runtime"
	"strings"
)

// TI is the interface that testing.T implements.
type TI interface {
	Error(args ...any)
	Helper()
}

func assertionCall(assertionName string) (call *ast.CallExpr, fset *token.FileSet, code string) {
	_, file, ln, ok := runtime.Caller(3)
	if !ok {
		return nil, nil, ""
	}

	code = codeStartingAtLine(file, ln)
	fset, call = parseAssertion(code, assertionName)
	if call == nil {
		return nil, nil, ""
	}

	return call, fset, code
}

func codeStartingAtLine(path string, ln int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	code := string(data)
	for range ln - 1 {
		var ok bool
		_, code, ok = strings.Cut(code, "\n")
		if !ok {
			return ""
		}
	}
	return code
}

func parseAssertion(code, assertionName string) (*token.FileSet, *ast.CallExpr) {
	assertionCallRegex := regexp.MustCompile(`(?m)[\pL\pN_][ \t]*.\s*` + assertionName + `\(`)

	assertionCallMatch := assertionCallRegex.FindStringIndex(code)
	if len(assertionCallMatch) < 1 {
		return nil, nil
	}

	code = code[assertionCallMatch[0]:]

	fset := token.NewFileSet()
	expr, err := parser.ParseExprFrom(fset, "", []byte(code), 0)
	if err != nil {
		if errList, _ := errors.AsType[scanner.ErrorList](err); errList != nil {
			if len(errList) > 1 {
				return nil, nil
			} else if !strings.HasPrefix(errList[0].Error(), "expected 'EOF'") {
				return nil, nil
			}
		} else {
			return nil, nil
		}
	}

	assertionCall, _ := expr.(*ast.CallExpr)
	if assertionCall == nil {
		return nil, nil
	}

	return fset, assertionCall
}

func astNodeToString(fset *token.FileSet, code string, n ast.Node) string {
	start := fset.Position(n.Pos()).Offset
	end := fset.Position(n.End()).Offset
	return code[start:end]
}
