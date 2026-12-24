//ff:func feature=features type=test control=iteration dimension=1
//ff:what MarshalLock — 어떤 문자열 키·값(잘못된 UTF-8은 !!binary로, 제어 문자, 빈 문자열, YAML 지시 문자, 긴 한글 키)도 버림 없이 써서 ParseLock으로 같은 Lock이 돌아온다(Encode·Close가 실패할 길이 없다는 근거)
package features

import (
	"maps"
	"strings"
	"testing"
)

func TestMarshalLock_AnyString(t *testing.T) {
	bad := string([]byte{0xff, 0xfe, 'a'}) // invalid UTF-8: yaml.v3 writes it as !!binary
	locks := []Lock{
		{Hashes: map[string]string{"": "", "\x00\x01": "\t\r\n", strings.Repeat("가", 2000): "x"}, Features: map[string]string{}},
		{Hashes: map[string]string{}, Features: map[string]string{"- x": ": y", "? k": "# c", "*a": "&b", "!t": "%d", "\xef\xbb\xbf": "\u2028\u0085", "null": "~"}},
	}
	for i, l := range locks {
		back, diags := ParseLock(LockName, MarshalLock(l))
		expectDiags(t, diags)
		if !maps.Equal(back.Hashes, l.Hashes) || !maps.Equal(back.Features, l.Features) {
			t.Errorf("lock %d round trip: got %+v, want %+v", i, back, l)
		}
	}
	// ParseLock takes only !!str keys and values, so invalid UTF-8 does not
	// round trip; MarshalLock still writes it, as !!binary, without error.
	if got := string(MarshalLock(Lock{Hashes: map[string]string{bad: bad}})); got != "hashes:\n  !!binary //5h: !!binary //5h\nfeatures: {}\n" {
		t.Errorf("invalid UTF-8 key and value: %q", got)
	}
}
