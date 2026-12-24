//ff:type feature=manifest type=model
//ff:what InvariantVerdict — 불변식 하나(check 또는 lint 쪽)의 그래프 판정
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// InvariantVerdict is the verdict of one invariant warrant in [-1, 1]:
// > 0 it stands, <= 0 a rebuttal prevails.
type InvariantVerdict struct {
	Invariant Invariant
	Level     diagnostic.Level
	Verdict   float64
}
