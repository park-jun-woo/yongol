//ff:func feature=features type=test control=sequence
//ff:what MarshalLock — 키 정렬·두 칸 들여쓰기 YAML을 쓰고, ParseLock으로 다시 읽으면 같은 Lock
package features

import (
	"maps"
	"testing"
)

func TestMarshalLock(t *testing.T) {
	l := Lock{Hashes: map[string]string{FileName: "sha256:aa"}, Features: map[string]string{"post": "sha256:bb", "account": "sha256:cc"}}
	got := string(MarshalLock(l))
	want := "hashes:\n  features.yaml: sha256:aa\nfeatures:\n  account: sha256:cc\n  post: sha256:bb\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	back, diags := ParseLock(LockName, []byte(got))
	expectDiags(t, diags)
	if !maps.Equal(back.Hashes, l.Hashes) || !maps.Equal(back.Features, l.Features) {
		t.Errorf("round trip: %+v", back)
	}
	if got := string(MarshalLock(Lock{})); got != "hashes: {}\nfeatures: {}\n" {
		t.Errorf("empty lock: %q", got)
	}
}
