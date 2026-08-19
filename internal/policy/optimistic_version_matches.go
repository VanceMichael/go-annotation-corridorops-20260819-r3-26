package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateOptimisticVersionMatches(ctx Context) (Result, error) {
	return evaluateDecisionOptimisticVersionMatches(ctx)
}

var _ = time.Second
var _ = fault.CodeInvalid
