//ff:type feature=hurl type=parser
//ff:what errText — 오류 종류별 설명·고칠 점 문구와 "Did you mean" 후보
package hurl

// errText is the wording of one error kind, taken from hurl_core 6.0.0:
// desc ("Parsing method"), fixme (may hold one %s for the error argument)
// and, for name errors, the valid names behind "Did you mean ...?" with
// the fallback sentence dflt.
type errText struct {
	desc  string
	fixme string
	valid []string
	dflt  string
}
