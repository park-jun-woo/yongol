//ff:func feature=hurl type=parser control=sequence
//ff:what Parse — .hurl 글 하나를 파싱한다. UTF-8이 아니면 HUP-001, 문법 오류는 HUP-002 하나, 파싱한 파일의 쓰지 않는 캡처는 HUL-002
package hurl

import (
	"strings"
	"unicode/utf8"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Parse parses the content of the .hurl file at path with the Hurl 6.0.0
// grammar. A leading BOM is skipped. Like hurl, it stops at the first
// syntax error: the file then has no entries and one HUP-002
// diagnostic. Text Hurl ignores is reported as HUP-003, and a capture
// the rest of a parsed file never reads as HUL-002 (lint). The returned
// file is never nil.
func Parse(path string, src []byte) (*File, []diagnostic.Diagnostic) {
	f := &File{Path: path}
	if !utf8.Valid(src) {
		return f, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: "file is not valid UTF-8"}}
	}
	var diags []diagnostic.Diagnostic
	r := newReader(strings.TrimPrefix(string(src), "\uFEFF"), diagnostic.Pos{File: path, Line: 1, Col: 1}, &diags)
	entries, err := hurlFile(r)
	if err != nil {
		d := diagnostic.Diagnostic{Pos: err.pos, Phase: diagnostic.PhaseParse, Code: CodeSyntax, Level: diagnostic.LevelCheck, Message: err.message()}
		if err.basis != "" {
			d.Basis = []string{err.basis}
		}
		diags = append(diags, d)
		return f, sortDiagnostics(diags)
	}
	f.Entries = entries
	diags = append(diags, unusedCaptures(f)...)
	return f, sortDiagnostics(diags)
}
