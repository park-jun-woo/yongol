//ff:type feature=tangdown type=model
//ff:what HostKind — host 함수 종류(rule, do)
package tangdown

// HostKind is the kind of a host function reference.
type HostKind string

// Host function kinds (GRAMMAR.md). TANGDOWN has no value call any more
// (tangdown TGP-020) and undo no longer exists.
const (
	HostRule HostKind = "rule" // rule declaration (`쓰는 규칙이다`) or case node function
	HostDo   HostKind = "do"   // do statement of an endpoint or event body
)
