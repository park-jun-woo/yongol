//ff:func feature=features type=test control=sequence
//ff:what 승인 해시 — path가 문자열이면 목록이 생기기 전에 계산한 값 그대로, 목록이면 순서와 무관하고 path마다 다르다
package features

import "testing"

func TestCanonPath(t *testing.T) {
	// Values computed before path took a list: approved .yongol locks hold them.
	old := Hash(mustParse(t, exampleFeatures()))
	if old.Hashes[FileName] != "sha256:51b0a2bebcfa7e8a1b4e9401284fb1fab4f6b3a8bc6333e7270214b8b2801d11" ||
		old.Features["account"] != "sha256:69c0a73124c2573c3410408ad507c0d6f8917d2c9d60a06c13f7a60ab8cf697d" ||
		old.Features["post"] != "sha256:1a5847c0be6924a29efb7ebc8c82ac85ebf72935a400f2599cb5b2bf792495f0" {
		t.Errorf("hash of an HTTP catalog changed: %+v", old)
	}
	hash := func(path string) string {
		return Hash(mustParse(t, "features:\n  - id: a\n    ops:\n      - {op: Check, path: "+path+"}\n")).Features["a"]
	}
	if h := hash("tool check"); h != "sha256:2711300161735962450fb92eb271c45c730d27258143d5b0bbcc44db005c635f" {
		t.Errorf("hash of a command catalog changed: %s", h)
	}
	list := hash("[tool check, GET /check]")
	if list != hash("[GET /check, tool check]") {
		t.Error("the order of the list must not matter")
	}
	if list == hash("tool check") || list == hash("[tool check, GET /checks]") || hash("[tool check]") == hash("tool check") {
		t.Error("a different path must change the hash")
	}
}
