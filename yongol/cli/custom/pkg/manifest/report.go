//ff:type feature=manifest type=model
//ff:what Report — 검사 결과(진단, 불변식 판정, 꺾인 반박, 생성 가능 여부)
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Report is the result of Check.
type Report struct {
	Diagnostics []diagnostic.Diagnostic // sorted by position, then rule ID
	Invariants  []InvariantVerdict      // graph verdict of each invariant with graph rules
	Suppressed  []Suppression           // graph rebuttals found but defeated or excluded
	// Generable is true when no check-level diagnostic exists. Lint never
	// blocks generation.
	Generable bool
}
