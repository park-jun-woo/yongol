//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what shapeCount — 묶음 안 응답 모양 글자의 가짓수
package oapg

// shapeCount is the number of distinct Shapes in group.
func shapeCount(group []entityResponse) int {
	seen := map[string]bool{}
	for _, r := range group {
		seen[r.Shape] = true
	}
	return len(seen)
}
