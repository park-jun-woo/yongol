//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what exampleCodes — explain 예시 하나를 앱 시트로 파싱하고, 파싱 check 진단이 없으면 Check까지 돌려 나온 코드들을 돌려준다
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// exampleCodes parses src as the app's sheet and, when it parses without
// check diagnostics, checks it; it returns the codes reported.
func exampleCodes(src string) []string {
	sheet, diags := Parse(FileName, []byte(src))
	if diagnostic.Generable(diags) {
		diags = append(diags, Check(&Set{Dir: ".", Shared: sheet})...)
	}
	var codes []string
	for _, d := range diags {
		codes = append(codes, d.Code)
	}
	return codes
}
