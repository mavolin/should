package should

import (
	"go/ast"
	"go/token"
)

// True asserts that the given boolean is true.
//
// If the assertion succeeds, true is returned; otherwise, false.
func True(t TI, got bool) bool {
	t.Helper()

	if !got {
		conditionError(t, "True", true)
		return false
	}
	return true
}

// False asserts that the given boolean is false.
//
// If the assertion succeeds, true is returned; otherwise, false.
func False(t TI, got bool) bool {
	t.Helper()

	if got {
		conditionError(t, "False", false)
		return false
	}
	return true
}

func conditionError(t TI, assertionName string, want bool) {
	t.Helper()

	call, fset, code := assertionCall(assertionName)
	if call == nil {
		t.Error("got !=", want)
		return
	}

	const condArgIdx = 1

	if len(call.Args) <= condArgIdx {
		t.Error("got !=", want)
		return
	}

	cond := call.Args[condArgIdx]

	binExpr, _ := cond.(*ast.BinaryExpr)
	if binExpr != nil {
		binaryExprConditionError(t, want, binExpr, fset, code)
		return
	}

	t.Error(astNodeToString(fset, code, cond), "!=", want)
}

func binaryExprConditionError(t TI, want bool, cond *ast.BinaryExpr, fset *token.FileSet, code string) {
	if !want {
		// We didn't want the condition to be true, so we don't need to invert it.
		t.Error(astNodeToString(fset, code, cond))
		return
	}

	invOp := invertBinOp(cond.Op)
	if invOp == token.ILLEGAL {
		t.Error(astNodeToString(fset, code, cond), "!=", want)
		return
	}

	opStr := invOp.String()
	lhsStr, rhsStr := astNodeToString(fset, code, cond.X), astNodeToString(fset, code, cond.Y)
	t.Error(lhsStr, opStr, rhsStr)
}

func invertBinOp(op token.Token) token.Token {
	switch op { //nolint:exhaustive // other operators have no inverse
	case token.LSS:
		return token.GEQ
	case token.LEQ:
		return token.GTR
	case token.EQL:
		return token.NEQ
	case token.GEQ:
		return token.LSS
	case token.GTR:
		return token.LEQ
	case token.NEQ:
		return token.EQL
	default:
		return token.ILLEGAL
	}
}
