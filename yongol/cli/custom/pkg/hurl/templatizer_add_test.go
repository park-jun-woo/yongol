//ff:func feature=hurl type=test control=sequence
//ff:what templatizer.add — 해석한 값은 value에, 원문(이스케이프 그대로)은 encoded에 차례로 붙고 조각·상태는 그대로
package hurl

import "testing"

func TestTemplatizerAdd(t *testing.T) {
	tz := &templatizer{}
	tz.add('a', "a")
	tz.add('\n', "\\n")
	tz.add('é', "\\u{e9}")
	if got := tz.value.String(); got != "a\né" {
		t.Errorf("value = %q, want %q", got, "a\né")
	}
	if got := tz.encoded.String(); got != "a\\n\\u{e9}" {
		t.Errorf("encoded = %q, want %q", got, "a\\n\\u{e9}")
	}
	if tz.parts != nil || tz.state != stString || tz.raw.Len() != 0 {
		t.Errorf("parts %v, state %d, raw %q; want nil, %d, empty", tz.parts, tz.state, tz.raw.String(), stString)
	}
}
