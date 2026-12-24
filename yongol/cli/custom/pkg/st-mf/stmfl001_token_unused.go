//ff:func feature=stmf type=rule control=iteration dimension=1
//ff:what STMFL-001 — bearer·hybrid app에서 토큰 쓰기와 그 쓰임이 짝이 맞지 않는다(로그인해야 보는 페이지가 있는데 토큰을 안 씀, 토큰을 쓰는데 쓰는 곳이 없음)
package stmf

// stmfl001TokenUnused warns, for an app whose effective auth mode is
// bearer or hybrid and whose pages call no operation that needs a token
// (that case is STMFV-001), when the token write and its use do not pair:
// pages whose access is auth but no token write (the generated guard
// never shows them), or a token write that neither a call nor such a page
// uses.
func stmfl001TokenUnused(in *input) []finding {
	var out []finding
	for _, a := range in.Apps {

		if f, ok := tokenUseMismatch(in, a); ok {
			out = append(out, f)
		}
	}
	return out
}
