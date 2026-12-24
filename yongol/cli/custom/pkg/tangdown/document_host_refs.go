//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.hostRefs — 문서의 host 함수 참조 전부(규칙 선언, 사안 노드 함수, 업무·내부 do)
package tangdown

// hostRefs collects every host function reference of d in source order:
// rule declarations (`쓰는 규칙이다`), case-local node functions, and the
// do statements of endpoint and internal bodies. Cross-document checking is
// not a host reference.
func (d *Document) hostRefs() []HostRef {
	var out []HostRef
	for _, r := range d.AST.Rules {
		if r.Using != nil {
			out = append(out, d.hostRef(*r.Using, HostRule, r.Line))
		}
	}
	for _, c := range d.AST.Cases {
		out = append(out, d.caseHostRefs(c)...)
	}
	for _, e := range d.execs() {
		if e.Func != nil {
			out = append(out, d.hostRef(*e.Func, HostDo, e.Line))
		}
	}
	return out
}
