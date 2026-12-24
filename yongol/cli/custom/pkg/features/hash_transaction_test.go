//ff:func feature=features type=test control=sequence
//ff:what Hash — transaction이 없는 op는 정규형에 키가 없어 옛 잠금 해시가 그대로이고, transaction: false를 적으면 그 feature 해시와 전체 해시만 바뀐다
package features

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHashTransaction(t *testing.T) {
	b, _ := json.Marshal(canonOp{Op: "A", Path: "POST /a", Desc: "d"})
	if string(b) != `{"op":"A","path":"POST /a","desc":"d","public":false}` {
		t.Errorf("op without transaction: %s", b)
	}
	off := false
	b, _ = json.Marshal(canonOp{Op: "A", Path: "POST /a", Desc: "d", Transaction: &off})
	if string(b) != `{"op":"A","path":"POST /a","desc":"d","public":false,"transaction":false}` {
		t.Errorf("op with transaction false: %s", b)
	}
	base := Hash(mustParse(t, exampleFeatures()))
	h := Hash(mustParse(t, strings.Replace(exampleFeatures(), "data: {posts: C, post_images: C}", "data: {posts: C, post_images: C}\n        transaction: false", 1)))
	if h.Features["post"] == base.Features["post"] || h.Features["account"] != base.Features["account"] || h.Hashes[FileName] == base.Hashes[FileName] {
		t.Errorf("transaction change: %+v", h)
	}
}
