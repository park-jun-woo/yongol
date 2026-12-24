//ff:func feature=hurl type=util control=sequence
//ff:what addQueryUse — variable 질의(variable "이름")면 그 글자 이름을 쓰임에 넣는다
package hurl

// addQueryUse adds the name a variable query reads (variable "name") to
// out. Other queries, and a name that holds a placeholder, add nothing.
func addQueryUse(q Query, out map[string]bool) {
	if q.Type != "variable" || len(q.Args) == 0 || q.Args[0].Template == nil {
		return
	}
	if name, ok := literalText(*q.Args[0].Template); ok {
		out[name] = true
	}
}
