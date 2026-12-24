//ff:func feature=manifest type=test control=sequence
//ff:what Parse 타입 오류 — 문자열·불·정수·실수·목록·맵 자리에 다른 YAML 종류가 오면 MFP-004를 값 위치에, 오류마다 하나씩 낸다
package manifest

import "testing"

func TestParseTypeError(t *testing.T) {
	_, diags := Parse("manifest.yaml", []byte(""+
		"metadata:\n"+
		"  name: 123\n"+
		"  description:\n"+
		"    x: 1\n"+
		"frontend:\n"+
		"  enabled: \"yes\"\n"+
		"backend: \n"+
		"  middleware:\n"+
		"    a: b\n"+
		"  rate_limit:\n"+
		"    - Login\n"+
		"  http:\n"+
		"    port: \"8080\"\n"+
		"  observability:\n"+
		"    tracing:\n"+
		"      sample_rate: high\n"+
		"      wrap_calls: yes\n"+
		"    metrics:\n"+
		"      buckets: [1, 2.5, x]\n"))
	expectDiags(t, diags, "MFP-004 2:9", "MFP-004 4:5", "MFP-004 6:12", "MFP-004 9:5", "MFP-004 11:5", "MFP-004 13:11", "MFP-004 16:20", "MFP-004 17:19", "MFP-004 19:25")
	expectMessage(t, diags, 0, `metadata.name must be a string, got !!int "123"`)
	expectMessage(t, diags, 1, `metadata.description must be a string, got a mapping`)
	expectMessage(t, diags, 2, `frontend.enabled must be a boolean (true or false), got !!str "yes"`)
	expectMessage(t, diags, 3, `backend.middleware must be a list, got a mapping`)
	expectMessage(t, diags, 4, `backend.rate_limit must be a mapping, got a list`)
	expectMessage(t, diags, 5, `backend.http.port must be an integer, got !!str "8080"`)
	expectMessage(t, diags, 6, `backend.observability.tracing.sample_rate must be a number, got !!str "high"`)
	expectMessage(t, diags, 7, `backend.observability.tracing.wrap_calls must be a boolean`)
	expectMessage(t, diags, 8, `backend.observability.metrics.buckets[2] must be a number, got !!str "x"`)
	_, diags = Parse("manifest.yaml", []byte("backend: go\nfrontend: [a]\n"))
	expectDiags(t, diags, "MFP-004 1:10", "MFP-004 2:11")
	expectMessage(t, diags, 0, `backend must be a mapping, got !!str "go"`)
	expectMessage(t, diags, 1, `frontend must be a mapping, got a list`)
}
