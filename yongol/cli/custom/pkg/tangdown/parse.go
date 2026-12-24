//ff:func feature=tangdown type=parser control=sequence
//ff:what Parse — TANGDOWN 원문을 locale(ko·en, manifest backend.tangdown)의 tangdown codec으로 파싱해 Document와 TGP-NNN 진단을 낸다(tangdown 절이 없으면 YGP-003, 모르는 locale이면 YGP-004)
package tangdown

import (
	"strconv"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Parse parses src in the surface language locale (GRAMMAR.md, the
// value of manifest.yaml backend.tangdown): ko with tangdown's codec/ko, en
// with codec/en. The document is always returned; its AST is nil when
// tangdown reports errors, which become tangdown's TGP-NNN diagnostics at their
// lines and columns (tangdownDiags). A source with no `## tangdown:` section at
// all is not a TANGDOWN document: one YGP-003 diagnostic, not parsed. Another
// locale parses nothing: one YGP-004 diagnostic, never a guess.
func Parse(path string, src []byte, kind Kind, locale string) (*Document, []diagnostic.Diagnostic) {
	d := &Document{Path: path, Kind: kind, Source: src}
	if !hasTangdownSection(src) {
		return d, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeNotTangdown, Message: "markdown file under services/ has no `## tangdown:` section; every .md there is a TANGDOWN document", Advice: "Move ordinary markdown (README, notes) out of services/, or write the TANGDOWN sections"}}
	}
	codec, ok := codecs[locale]
	if !ok {
		return d, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeTangdownCodec, Message: "TANGDOWN surface language " + strconv.Quote(locale) + " is not \"ko\" or \"en\"", Advice: "Set manifest.yaml backend.tangdown to ko or en"}}
	}
	enc, err := codec.Encode(src, path)
	if err != nil {
		return d, d.tangdownDiags(err)
	}
	d.AST = enc.AST
	return d, nil
}
