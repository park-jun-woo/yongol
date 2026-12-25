//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what checkCodeMeta — codes.yaml 항목 하나의 규칙 메타(불변식·경로 이유·면제·우선순위·근거)가 규칙 표·Go 정의와 맞는지
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkCodeMeta asserts the rule metadata of one codes.yaml entry: only a
// code of the rules table has invariant, why, except or supersedes; the
// invariant and the exemptions are names defined in Go (an exemption is
// one Conditions.holds knows); every supersede target is another rule of
// the table; a basis is written for every rule and retired code, and for
// nothing else (parse codes, the internal error).
func checkCodeMeta(t *testing.T, c diagnostic.CodeInfo, table map[string]bool) {
	t.Helper()
	invariants := map[Invariant]bool{IDoc: true, IAuth: true, IToken: true, ICSRF: true, IAbuse: true, IMFA: true, IHTTP: true, IOrigin: true, IHeader: true, IObs: true, IStore: true, IApp: true, IFront: true}
	all := Conditions{NoCookie: true, Cookie: true, Proxy: true, MFAOff: true, CORSOff: true, TraceOff: true, FrontOff: true, OpenCLI: true, Tongmun: true}
	isRule := table[c.Code]
	meta := c.Invariant != "" || c.Why != "" || len(c.Except) > 0 || len(c.Supersedes) > 0
	if meta != isRule || (c.Basis != "") != (isRule || c.Retired) {
		t.Errorf("%s: rule meta %v, basis %q; want rule meta iff in the rules table, basis iff a rule or retired", c.Code, meta, c.Basis)
	}
	if isRule && !invariants[Invariant(c.Invariant)] {
		t.Errorf("%s: invariant %q is not defined in Go", c.Code, c.Invariant)
	}
	for _, x := range c.Except {
		if !all.holds(Cond(x)) {
			t.Errorf("%s: except %q is not an exemption condition defined in Go", c.Code, x)
		}
	}
	for _, s := range c.Supersedes {
		if !table[s] || s == c.Code {
			t.Errorf("%s: supersedes %s, which is not another live rule of the table", c.Code, s)
		}
	}
}
