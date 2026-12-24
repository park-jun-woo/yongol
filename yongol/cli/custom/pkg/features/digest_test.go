//ff:func feature=features type=test control=sequence
//ff:what digest — "sha256:"+64자 16진, 같은 값은 같은 해시, 다른 값은 다른 해시, 정규화 방식(v2: 시작 상태 + 상태 → 다음 상태)이 바뀌면 고정 값이 깨진다. 문서 전체 해시도 v2 잠금과 같은 값으로 고정
package features

import (
	"regexp"
	"testing"
)

func TestDigest(t *testing.T) {
	a := digest(canonTable{Key: "posts", Name: "판매글"})
	if !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(a) {
		t.Fatalf("format: %q", a)
	}
	if a != digest(canonTable{Key: "posts", Name: "판매글"}) {
		t.Error("equal values must hash alike")
	}
	if a == digest(canonTable{Key: "posts", Name: "판매 글"}) {
		t.Error("different values must hash apart")
	}
	// pinned: a change here means every lock in the wild is invalidated; bump hashScheme deliberately
	if a != "sha256:551065032be4aedbd069fa078cc5a6dd9466e4d8e9639096191268f8a28c44ac" {
		t.Errorf("pinned digest changed: %s", a)
	}
	s := digest(canonTableOf("posts", Table{Name: "판매글", States: []State{{Name: "판매중", Next: []string{"예약중"}}, {Name: "예약중", Next: []string{"판매중", "거래완료"}}, {Name: "거래완료"}}}))
	if s != "sha256:ce737a97bb1c82a56670af7a8602041ab3f6e8564fbbe7f24273552ea4a691d7" {
		t.Errorf("pinned digest with states changed: %s", s)
	}
	// pinned: the whole-file digest is the one v2 locks (and locks of catalogs with roles: []) hold
	if d := digest(canonDocument{Tables: []canonTable{}, Features: map[string]string{"a": "x"}}); d != "sha256:187d97751031b429a606a3afe545c86b12a5e06c13dee711d26587ca52f38b32" {
		t.Errorf("pinned document digest changed: %s", d)
	}
}
