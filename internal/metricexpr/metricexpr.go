// Package metricexpr evaluates mathematical expressions over Netdata dimension values.
package metricexpr

import (
	"fmt"
	"math"
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

var customHelperNames = map[string]struct{}{
	"abs":   {},
	"min":   {},
	"max":   {},
	"round": {},
	"floor": {},
	"ceil":  {},
	"clamp": {},
	"sqrt":  {},
}

func mustFloat(v any) float64 {
	if f, ok := anyToFloat64(v); ok {
		return f
	}
	return math.NaN()
}

func injectHelpers(env map[string]any) {
	env["abs"] = func(x any) float64 { return math.Abs(mustFloat(x)) }
	env["min"] = func(a, b any) float64 { return math.Min(mustFloat(a), mustFloat(b)) }
	env["max"] = func(a, b any) float64 { return math.Max(mustFloat(a), mustFloat(b)) }
	env["round"] = func(x any) float64 { return math.Round(mustFloat(x)) }
	env["floor"] = func(x any) float64 { return math.Floor(mustFloat(x)) }
	env["ceil"] = func(x any) float64 { return math.Ceil(mustFloat(x)) }
	env["sqrt"] = func(x any) float64 { return math.Sqrt(math.Max(0, mustFloat(x))) }
	env["clamp"] = func(x, lo, hi any) float64 {
		xv, lov, hiv := mustFloat(x), mustFloat(lo), mustFloat(hi)
		if xv < lov {
			return lov
		}
		if xv > hiv {
			return hiv
		}
		return xv
	}
}

var (
	compileMu sync.Mutex
	programs  = make(map[string]*vm.Program)
)

func compileProgram(exprStr string) (*vm.Program, error) {
	compileMu.Lock()
	defer compileMu.Unlock()
	if p, ok := programs[exprStr]; ok {
		return p, nil
	}
	p, err := expr.Compile(exprStr,
		expr.AllowUndefinedVariables(),
		expr.AsFloat64(),
	)
	if err != nil {
		return nil, err
	}
	programs[exprStr] = p
	return p, nil
}

// Validate checks whether an expression compiles cleanly.
func Validate(exprStr string) error {
	if exprStr == "" {
		return nil
	}
	_, err := compileProgram(exprStr)
	return err
}

// ClearProgramCache clears compiled expression cache (for tests).
func ClearProgramCache() {
	compileMu.Lock()
	defer compileMu.Unlock()
	programs = make(map[string]*vm.Program)
}

func anyToFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint:
		return float64(x), true
	case uint64:
		return float64(x), true
	default:
		return 0, false
	}
}

func runToFloat64(p *vm.Program, env map[string]any) (float64, error) {
	out, err := expr.Run(p, env)
	if err != nil {
		return 0, err
	}
	f, ok := anyToFloat64(out)
	if !ok {
		return 0, fmt.Errorf("expression result is not numeric")
	}
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return math.NaN(), nil
	}
	return f, nil
}

// EvalScalar evaluates an expression against a map of dimension values.
func EvalScalar(exprStr string, env map[string]float64) (float64, error) {
	if exprStr == "" {
		return 0, fmt.Errorf("empty expression")
	}
	p, err := compileProgram(exprStr)
	if err != nil {
		return 0, err
	}
	m := make(map[string]any, len(env)+len(customHelperNames))
	injectHelpers(m)
	for k, v := range env {
		m[k] = v
	}
	return runToFloat64(p, m)
}

// EvalSeries evaluates an expression point-by-point across aligned dimension series.
func EvalSeries(exprStr string, series map[string][]float64) ([]float64, error) {
	if exprStr == "" {
		return nil, fmt.Errorf("empty expression")
	}
	p, err := compileProgram(exprStr)
	if err != nil {
		return nil, err
	}
	n := minSeriesLen(series)
	if n == 0 {
		return nil, fmt.Errorf("no series points")
	}
	out := make([]float64, n)
	env := make(map[string]any, len(series)+len(customHelperNames))
	injectHelpers(env)
	for i := 0; i < n; i++ {
		hasNaN := false
		for k, pts := range series {
			if i < len(pts) {
				v := pts[i]
				if math.IsNaN(v) || math.IsInf(v, 0) {
					hasNaN = true
					break
				}
				env[k] = v
			}
		}
		if hasNaN {
			out[i] = math.NaN()
			continue
		}
		v, err := runToFloat64(p, env)
		if err != nil {
			out[i] = math.NaN()
			continue
		}
		out[i] = v
	}
	return out, nil
}

func minSeriesLen(series map[string][]float64) int {
	if len(series) == 0 {
		return 0
	}
	minLen := -1
	for _, pts := range series {
		if len(pts) == 0 {
			return 0
		}
		if minLen < 0 || len(pts) < minLen {
			minLen = len(pts)
		}
	}
	return minLen
}
