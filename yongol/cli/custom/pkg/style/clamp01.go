//ff:func feature=style type=util control=sequence
//ff:what clamp01 — 수를 0~1로 자른다
package style

// clamp01 limits v to [0, 1].
func clamp01(v float64) float64 {
	return min(max(v, 0), 1)
}
