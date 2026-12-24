//ff:func feature=cli type=test control=sequence
//ff:what fixOf — 진단의 Advice가 먼저, 없으면 코드의 fix, 둘 다 없으면 ""
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFixOf(t *testing.T) {
	fixes := map[string]string{"FTP-002": "close the bracket"}
	if got := fixOf(diagnostic.Diagnostic{Code: "FTP-002", Advice: "add ]"}, fixes); got != "add ]" {
		t.Errorf("advice: %q", got)
	}
	if got := fixOf(diagnostic.Diagnostic{Code: "FTP-002"}, fixes); got != "close the bracket" {
		t.Errorf("fix: %q", got)
	}
	if got := fixOf(diagnostic.Diagnostic{Code: "FTP-999"}, fixes); got != "" {
		t.Errorf("none: %q", got)
	}
}
