//ff:func feature=manifest type=test-helper control=sequence
//ff:what specsDiagsBare — manifest.yaml 원문만(명세 폴더 없이) 파싱하고, 파싱되면 검사한 진단
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// specsDiagsBare parses src and checks it without a specs folder.
func specsDiagsBare(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	doc, diags := Parse("manifest.yaml", []byte(src))
	if len(diags) != 0 {
		return diags
	}
	return Check(doc, Options{}).Diagnostics
}
