//ff:func feature=manifest type=test control=sequence
//ff:what checkWith — 우선순위가 순환하는 규칙 표는 MFV-056 진단(생성 불가), 정상이면 진단을 위치 순으로 돌려준다
package manifest

import (
	"testing"
)

func TestCheckWith(t *testing.T) {
	cyclic := []rule{
		{ID: "A", Invariant: IDoc, Graph: true, Detect: mh01APIVersion, Supersedes: []RuleID{"B"}},
		{ID: "B", Invariant: IDoc, Graph: true, Detect: mh01APIVersion, Supersedes: []RuleID{"A"}},
	}
	doc, _ := Parse("manifest.yaml", []byte("kind: Project\n"))
	r := checkWith(cyclic, doc, Options{})
	if len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != CodeInternal || r.Diagnostics[0].File != "manifest.yaml" || r.Generable {
		t.Fatalf("got %v generable %v, want one MFV-056 that stops generation", r.Diagnostics, r.Generable)
	}
	r = checkWith(rules[:2], doc, Options{})
	if len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != "MFV-001" {
		t.Fatalf("got %v, want one MFV-001", r.Diagnostics)
	}
	// Two diagnostics come back sorted by position: kind (line 1) before apiVersion (line 2).
	doc, _ = Parse("manifest.yaml", []byte("kind: Thing\napiVersion: v0\n"))
	r = checkWith(rules[:2], doc, Options{})
	if len(r.Diagnostics) != 2 || r.Diagnostics[0].Code != "MFV-002" || r.Diagnostics[1].Code != "MFV-001" {
		t.Fatalf("got %v, want [MFV-002 MFV-001]", r.Diagnostics)
	}
}
