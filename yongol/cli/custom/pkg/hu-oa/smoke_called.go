//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what smokeCalled — smoke.hurl 요청이 부르는 operation 집합
package huoa

// smokeCalled returns the operations the requests of smoke.hurl call.
func smokeCalled(calls []call) map[*operation]bool {
	out := map[*operation]bool{}
	for _, c := range calls {
		if c.Op != nil && isSmoke(c.File) {
			out[c.Op] = true
		}
	}
	return out
}
