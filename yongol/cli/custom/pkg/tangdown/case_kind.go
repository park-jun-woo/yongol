//ff:type feature=tangdown type=model
//ff:what CaseKind — 판정 대상 사안 종류(전이; 빈 값은 일반 공유 판정)
package tangdown

// CaseKind classifies a resource case by its name form. The empty kind
// is a general shared case (any name that is not a transition), such as
// a row-exists check or a permission judged by a tangstd policy rule.
type CaseKind string

// Resource case kinds.
const (
	CaseTransition CaseKind = "transition" // "From → To"
)
