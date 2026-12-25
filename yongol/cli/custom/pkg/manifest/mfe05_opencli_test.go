//ff:func feature=manifest type=test control=selection
//ff:what 순수 OpenCLI의 프런트엔드는 원인 오류만 내고 종속 검사를 생략하며, OpenAPI가 있는 복합은 허용하고 필수 설정을 검사한다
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
	in = testInput(t, "backend: {controller: [openapi, opencli]}\nfrontend: {enabled: true}\n")
	expectFindings(t, mfe05OpenCLI(in))
	expectFindings(t, mfe04Required(in), "frontend.lang", "frontend.framework")
	expectFindings(t, mh11LogoRequired(in), "metadata.logo")
	if !in.e.Frontend || conditionsOf(in).FrontOff {
		t.Fatal("OpenAPI beside OpenCLI should keep frontend inputs")
	}
}
