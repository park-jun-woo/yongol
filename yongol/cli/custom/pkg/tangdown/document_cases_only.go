//ff:func feature=tangdown type=util control=sequence
//ff:what Document.casesOnly — feature 폴더의 사안 전용 문서(업무·내부 없이 판정만)인가
package tangdown

// casesOnly reports whether d is a cases-only document of a feature
// folder: a flow document without endpoint and internal trigger. Like a
// resource document it only judges; the documents of its TANGDOWN package
// use its cases by name.
func (d *Document) casesOnly() bool {
	return d.Kind == KindFlow && len(d.AST.Provides) == 0 && len(d.AST.Internals) == 0
}
