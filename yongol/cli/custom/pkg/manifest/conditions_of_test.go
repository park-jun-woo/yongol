//ff:func feature=manifest type=test control=sequence
//ff:what conditionsOf — 쿠키 전송·신뢰 프록시·2FA·CORS·트레이싱·프런트엔드 조건을 계산한다(X-FRONT-OFF는 enabled: false일 때만)
package manifest

import "testing"

func TestConditionsOf(t *testing.T) {
	c := conditionsOf(testInput(t, "backend:\n  auth: {type: jwt, mode: cookie, mfa: {}}\n  http: {trusted_proxies: [\"10.0.0.0/8\"]}\n  cors: {enabled: true}\n  observability: {tracing: {enabled: true}}\nfrontend: {lang: typescript}\n"))
	want := Conditions{Cookie: true, Proxy: true}
	if c != want {
		t.Errorf("got %+v, want %+v", c, want)
	}
	c = conditionsOf(testInput(t, "backend:\n  http: {}\n"))
	want = Conditions{NoCookie: true, MFAOff: true, CORSOff: true, TraceOff: true}
	if c != want {
		t.Errorf("no frontend block is not off: got %+v, want %+v", c, want)
	}
	c = conditionsOf(testInput(t, "frontend: {enabled: false, lang: typescript, framework: react}\n"))
	want.FrontOff = true
	if c != want {
		t.Errorf("enabled: false is off: got %+v, want %+v", c, want)
	}
	c = conditionsOf(testInput(t, "backend:\n  controller: opencli\n  auth: {type: jwt, mode: hybrid, mfa: {enabled: false}}\n  cors: {enabled: false}\n  observability: {tracing: {enabled: false}}\nfrontend: {enabled: true}\n"))
	want = Conditions{OpenCLI: true, Cookie: true, MFAOff: true, CORSOff: true, TraceOff: true, FrontOff: true}
	if c != want {
		t.Errorf("OpenCLI with explicit switches: got %+v, want %+v", c, want)
	}
	c = conditionsOf(testInput(t, "backend:\n  auth: {type: tongmun}\n"))
	want = Conditions{NoCookie: true, MFAOff: true, CORSOff: true, TraceOff: true, Tongmun: true}
	if c != want {
		t.Errorf("tongmun has no transport: got %+v, want %+v", c, want)
	}
}
