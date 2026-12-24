//ff:type feature=manifest type=model
//ff:what Invariant — 주장 아래 불변식 이름(그래프의 warrant)
package manifest

// Invariant names a warrant of the claim "the generated code builds and
// behaves as declared" (see RULES.md). Rules are rebuttals of one invariant.
type Invariant string

// Invariants.
const (
	IDoc    Invariant = "I-DOC"
	IAuth   Invariant = "I-AUTH"
	IToken  Invariant = "I-TOKEN"
	ICSRF   Invariant = "I-CSRF"
	IAbuse  Invariant = "I-ABUSE"
	IMFA    Invariant = "I-MFA"
	IHTTP   Invariant = "I-HTTP"
	IOrigin Invariant = "I-ORIGIN"
	IHeader Invariant = "I-HEADER"
	IObs    Invariant = "I-OBS"
	IStore  Invariant = "I-STORE"
	IApp    Invariant = "I-APP"
	IFront  Invariant = "I-FRONT"
)
