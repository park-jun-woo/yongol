//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what mark — 이름들을 두 집합에 넣는다
package asyncapi

func mark(names []string, a, b map[string]bool) {
	for _, name := range names {
		a[name], b[name] = true, true
	}
}
