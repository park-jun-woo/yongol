//ff:func feature=oatg type=util control=sequence
//ff:what isRequestRoot — 맥락 루트가 생성 다리가 요청에서 채우는 request·query면 참
package oatg

// isRequestRoot reports whether root is one the generated bridge fills
// from the decoded request: request or query.
func isRequestRoot(root string) bool {
	return root == rootRequest || root == rootQuery
}
