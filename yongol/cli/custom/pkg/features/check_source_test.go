//ff:func feature=features type=test-helper control=sequence
//ff:what checkSource — features.yaml 원문을 CLI처럼 검사한다: Parse, 파싱 진단이 없으면 Check
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// checkSource checks features.yaml source the way the CLI does: Parse,
// then Check when parsing reported nothing.
func checkSource(src string) []diagnostic.Diagnostic {
	doc, diags := Parse(FileName, []byte(src))
	if len(diags) != 0 {
		return diags
	}
	return Check(doc)
}
