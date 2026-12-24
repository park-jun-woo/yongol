//ff:type feature=hurl type=parser
//ff:what predicateSpec — 술어 하나의 철자(옛 단어 꼴 포함), 값 여부, 허용 값 종류
package hurl

// predicateSpec describes one predicate function. op is the current
// spelling; word, when set, is the deprecated word spelling tried first
// ("equals" before "=="). An operator takes zero or more spaces before its
// value, a word one or more. allowed, when set, lists the value kinds
// accepted (other kinds fail non-recoverably at the value).
type predicateSpec struct {
	op       string
	word     string
	hasValue bool
	allowed  []ValueKind
}
