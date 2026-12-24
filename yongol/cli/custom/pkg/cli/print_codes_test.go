//ff:func feature=cli type=test control=sequence
//ff:what printCodes — 코드·수준·요약 한 줄씩, 은퇴 코드는 (retired)
package cli

import (
	"bytes"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPrintCodes(t *testing.T) {
	s := &ssot{Prefixes: []string{"FT"}, Codes: func() []diagnostic.CodeInfo {
		return []diagnostic.CodeInfo{
			{Code: "FTP-001", Level: diagnostic.LevelCheck, Summary: "file cannot be read"},
			{Code: "FTL-001", Level: diagnostic.LevelLint, Retired: true},
			{Code: "MFP-001", Level: diagnostic.LevelCheck, Summary: "other"},
		}
	}}
	var b bytes.Buffer
	printCodes(&b, s)
	if want := "FTP-001  check file cannot be read\nFTL-001  lint  (retired)\n"; b.String() != want {
		t.Errorf("got %q", b.String())
	}
}
