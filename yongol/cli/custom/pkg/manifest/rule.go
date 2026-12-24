//ff:type feature=manifest type=model
//ff:what rule — 규칙 하나(ID, 탐지 함수, 그리고 코드표의 불변식·경로, TANGDOWN의 면제·우선순위). 수준은 코드 글자
package manifest

// rule is one check rule. The rules table writes only its ID and detector;
// withCodeMeta resolves its metadata and graph edges. Its level follows
// the code letter. Graph rules use the Toulmin graph for exemptions,
// priorities and waivers. Simple rules emit findings directly.
type rule struct {
	ID         RuleID
	Invariant  Invariant
	Graph      bool   // judged through the graph (derived: except, supersedes, lint or superseded)
	Why        string // why this path (codes.yaml why)
	Detect     func(*input) []Finding
	Except     []Cond   // exemptions (except nodes attacking this rule)
	Supersedes []RuleID // rules this one crisply excludes while it stands
}
