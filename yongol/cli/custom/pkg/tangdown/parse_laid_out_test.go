//ff:func feature=tangdown type=test control=sequence
//ff:what parseLaidOut — 배치 밖 파일은 파싱 없이 YGP-002, 배치 안은 자리로 정한 종류로 파싱
package tangdown

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseLaidOut(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(root, "a", "b", "c.txt")
	d, diags := parseLaidOut(root, outside, "ko")
	if d != nil || len(diags) != 1 || diags[0].Code != CodeLayout || diags[0].Pos != (diagnostic.Pos{File: outside}) || diags[0].Advice == "" {
		t.Errorf("outside = %+v, %+v", d, diags)
	}
	flow := filepath.Join(root, "feat", "Op.md")
	infraWrite(t, flow, infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n"))
	d, diags = parseLaidOut(root, flow, "ko")
	if len(diags) != 0 || d == nil || d.Kind != KindFlow || d.AST == nil {
		t.Errorf("flow = %+v, %v", d, diags)
	}
	res := filepath.Join(root, "things.md")
	d, diags = parseLaidOut(root, res, "ko")
	if d == nil || d.Kind != KindResource || len(diags) != 1 || diags[0].Code != CodeRead {
		t.Errorf("unreadable resource = %+v, %v", d, diags)
	}
}

func TestNestedServiceReference(t *testing.T) {
	root := filepath.Join(t.TempDir(), ServicesDir)
	path := filepath.Join(root, "a", "b", "Run.md")
	source := flowDoc("Run", minCase)
	for _, tc := range []struct {
		ref   string
		valid bool
	}{{"../../other", true}, {"../../../outside", false}} {
		infraWrite(t, path, strings.Replace(source, "`..`", "`"+tc.ref+"`", 1))
		d, ds := parseLaidOut(root, path, "ko")
		if len(ds) > 0 || d.AST == nil {
			t.Fatal(ds)
		}
		if (len(tg22SeePath(d)) == 0) != tc.valid {
			t.Fatal(tc.ref)
		}
		if tc.valid {
			k, ok := d.caseRefKey("자원", "확인")
			if !ok || k != caseKey(filepath.Join(root, "other"), "확인") {
				t.Fatal(k)
			}
		}
	}
}
