//ff:func feature=manifest type=test control=selection
//ff:what OpenCLI 프런트엔드 조합에서 원인 오류를 유지하고 종속 검사를 생략한다
package manifest

import "testing"

func TestMfe05OpenCLI(t *testing.T) {
	in := testInput(t, "backend: {controller: opencli}\nfrontend: {enabled: true}\n")
	expectFindings(t, mfe05OpenCLI(in), "frontend.enabled")
	expectFindings(t, mfe04Required(in))
	expectFindings(t, mh11LogoRequired(in))
	if in.e.Frontend || !conditionsOf(in).FrontOff {
		t.Fatal("OpenCLI should skip frontend inputs")
	}
}
