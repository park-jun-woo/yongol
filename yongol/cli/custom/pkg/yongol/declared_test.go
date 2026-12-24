//ff:func feature=orchestrator type=test control=sequence
//ff:what declared 시험 — 파싱된 manifest는 그 선언, 없거나 check 진단이 있으면 빈 선언
package yongol

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDeclared(t *testing.T) {
	m := &manifest.Manifest{Features: "features/"}
	doc := &manifest.Document{Manifest: m}
	bad := []diagnostic.Diagnostic{{Level: diagnostic.LevelCheck, Code: "MFP-001"}}
	if declared(doc, nil) != m {
		t.Fatal("parsed: want its manifest")
	}
	if got := declared(doc, bad); got == m || got.Features != "" {
		t.Fatalf("check diagnostic: got %+v", got)
	}
	if got := declared(nil, nil); got == nil || got.Features != "" {
		t.Fatalf("nil document: got %+v", got)
	}
}
