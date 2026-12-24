//ff:type feature=postgres type=model
//ff:what tagSpec — 주석 표시 하나가 붙을 수 있는 대상과 받는 인자
package postgres

// tagSpec says which elements an annotation may attach to and which
// arguments it takes.
type tagSpec struct {
	targets  []elemKind
	required []string
	optional []string
}
