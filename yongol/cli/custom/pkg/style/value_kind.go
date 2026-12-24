//ff:func feature=style type=util control=selection
//ff:what valueKind — 토큰이 받는 값 꼴(하위 속성이면 그 꼴, 아니면 네임스페이스의 꼴)
package style

// valueKind returns the value form t takes: its sub-property's, else its
// namespace's, else any literal.
func valueKind(t Token) string {
	kind, ok := valueKinds[t.Namespace]
	switch {
	case t.Sub != "" && subKinds[t.Sub] != "":
		return subKinds[t.Sub]
	case t.Sub != "":
		return kindAny
	case ok:
		return kind
	default:
		return kindAny
	}
}
