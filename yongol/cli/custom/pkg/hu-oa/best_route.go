//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what bestRoute — 경로가 맞는 OpenAPI 경로 중 글자 segment가 가장 많은 것(같으면 app·경로 순 첫째)의 operation
package huoa

// bestRoute returns an operation of the route segs match best: the most
// literal segments, ties to the first in app and route order (ops is in
// that order). Nil when no route matches.
func bestRoute(ops []operation, segs []string) *operation {
	var best *operation
	most := -1
	for i := range ops {
		n, ok := matchRoute(ops[i].Route, segs)
		if ok && n > most {
			best, most = &ops[i], n
		}
	}
	return best
}
