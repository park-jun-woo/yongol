//ff:func feature=manifest type=test control=sequence
//ff:what Parse 빈 입력 — 빈 파일·주석뿐·"---"·null 문서는 진단 없음, 값 없는 블록은 nil(위치는 적힘), 스칼라 문서는 MFP-004
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseEmpty(t *testing.T) {
	doc := mustParse(t, "")
	if doc.Manifest == nil || doc.Source == nil || len(doc.Source.Positions) != 0 {
		t.Fatalf("empty file: %+v", doc)
	}
	if p := doc.Source.At("backend.auth"); p != (diagnostic.Pos{File: "manifest.yaml", Line: 1, Col: 1}) {
		t.Errorf("At on an empty file = %+v", p)
	}
	mustParse(t, "# only a comment\n")
	mustParse(t, "---\n")
	mustParse(t, "~\n")
	doc = mustParse(t, "frontend:\nbackend:\n  auth:\n  rate_limit: ~\n  middleware: null\n")
	m := doc.Manifest
	if m.Frontend != nil || m.Backend.Auth != nil || m.Backend.RateLimit != nil || m.Backend.Middleware != nil {
		t.Errorf("null blocks must stay nil: %+v %+v", m.Frontend, m.Backend)
	}
	expectPos(t, doc.Source, "frontend", 1, 1)
	expectPos(t, doc.Source, "backend.auth", 3, 3)
	_, diags := Parse("manifest.yaml", []byte("hello\n"))
	expectDiags(t, diags, "MFP-004 1:1")
	expectMessage(t, diags, 0, `the document must be a mapping, got !!str "hello"`)
}
