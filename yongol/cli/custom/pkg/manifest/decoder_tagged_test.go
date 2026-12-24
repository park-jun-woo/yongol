//ff:func feature=manifest type=test control=sequence
//ff:what decoder.tagged — 정수 넘침은 태그가 맞아도 MFP-004, 정수로 못 읽는 큰 수는 실수로 보아 MFP-004, 실수 자리의 정수는 받는다
package manifest

import "testing"

func TestDecoderTagged(t *testing.T) {
	_, diags := Parse("manifest.yaml", []byte("backend:\n  http:\n    port: 9223372036854775808\n"))
	expectDiags(t, diags, "MFP-004 3:11")
	expectMessage(t, diags, 0, "backend.http.port: ")
	expectMessage(t, diags, 0, "cannot unmarshal !!int")
	_, diags = Parse("manifest.yaml", []byte("backend:\n  http:\n    port: 99999999999999999999\n"))
	expectDiags(t, diags, "MFP-004 3:11")
	expectMessage(t, diags, 0, `backend.http.port must be an integer, got !!float "99999999999999999999"`)
	_, diags = Parse("manifest.yaml", []byte("backend:\n  http:\n    port: 1.5\n"))
	expectDiags(t, diags, "MFP-004 3:11")
	doc := mustParse(t, "backend:\n  http:\n    port: 0x1F\n  observability:\n    tracing:\n      sample_rate: 1\n")
	if doc.Manifest.Backend.HTTP.Port != 31 || *doc.Manifest.Backend.Observability.Tracing.SampleRate != 1 {
		t.Errorf("port %d, sample_rate %v", doc.Manifest.Backend.HTTP.Port, *doc.Manifest.Backend.Observability.Tracing.SampleRate)
	}
}
