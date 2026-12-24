//ff:func feature=orchestrator type=test control=sequence
//ff:what parseHurl 시험 — tests/가 없으면 nil, 있으면 app 폴더의 tests/ 아래 파일을 읽는다
package yongol

import (
	"path/filepath"
	"testing"
)

func TestParseHurl(t *testing.T) {
	app := filepath.Join(writeTree(t, accountFiles), "account")
	if got, diags := parseHurl(app, SSOTAbsent); got != nil || diags != nil {
		t.Fatalf("absent: %v %v", got, diags)
	}
	if got, diags := parseHurl(app, SSOTPopulated); len(got) != 1 || len(diags) != 0 {
		t.Fatalf("present: %v %v", got, diags)
	}
}
