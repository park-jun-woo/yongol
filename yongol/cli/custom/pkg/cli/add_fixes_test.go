//ff:func feature=cli type=test control=sequence
//ff:what addFixes — fix가 있는 코드만 넣고, 빈 fix는 넣지 않는다
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAddFixes(t *testing.T) {
	s := ssot{Prefixes: []string{"FT"}, Codes: func() []diagnostic.CodeInfo {
		return []diagnostic.CodeInfo{{Code: "FTP-001", Fix: "create it"}, {Code: "FTP-002"}}
	}}
	out := map[string]string{}
	addFixes(out, &s)
	if len(out) != 1 || out["FTP-001"] != "create it" {
		t.Errorf("got %v", out)
	}
}
