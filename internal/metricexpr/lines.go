package metricexpr

import (
	"sort"
	"strings"
)

// NonEmptyExprLines splits a multi-line expression string into trimmed non-empty lines.
func NonEmptyExprLines(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, "\n")
	var out []string
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// SplitLabeledExpr supports optional "Label: expression" syntax while avoiding ternary "? :" ambiguity.
func SplitLabeledExpr(line string) (label, exprStr string) {
	t := strings.TrimSpace(line)
	idx := strings.Index(t, ":")
	if idx <= 0 {
		return "", t
	}
	prefix := strings.TrimSpace(t[:idx])
	rest := strings.TrimSpace(t[idx+1:])
	if rest == "" || strings.ContainsAny(prefix, "?()=<>!&|*+") {
		return "", t
	}
	return prefix, rest
}

// CompositeEnvDimensionIDs returns the sorted unique union of referenced variable names across all lines.
func CompositeEnvDimensionIDs(lines []string) ([]string, error) {
	seen := make(map[string]struct{})
	for _, ln := range lines {
		_, exprOnly := SplitLabeledExpr(ln)
		ids, err := IdentifierNames(exprOnly)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			seen[id] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out, nil
}
