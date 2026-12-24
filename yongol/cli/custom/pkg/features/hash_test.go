//ff:func feature=features type=test control=sequence
//ff:what Hash — 꼴(키 순서·공백·따옴표·주석·목록 순서·시작 상태 밖의 상태 순서)이 달라도 같은 해시, 내용(전이·시작 상태 포함)이 바뀌면 그 feature 해시와 전체 해시만, 안 쓰는 테이블은 전체 해시만 바뀐다
package features

import (
	"maps"
	"strings"
	"testing"
)

func TestHash(t *testing.T) {
	base := Hash(mustParse(t, exampleFeatures()))
	if len(base.Features) != 2 || base.Features["post"] == "" || base.Features["account"] == "" || base.Hashes[FileName] == "" {
		t.Fatalf("lock: %+v", base)
	}
	if again := Hash(mustParse(t, exampleFeatures())); !maps.Equal(again.Features, base.Features) || !maps.Equal(again.Hashes, base.Hashes) {
		t.Error("hash must be deterministic")
	}
	if re := Hash(mustParse(t, reformattedFeatures())); !maps.Equal(re.Features, base.Features) || !maps.Equal(re.Hashes, base.Hashes) {
		t.Errorf("formatting must not change hashes:\n%+v\n%+v", re, base)
	}

	// an op desc in post changes post and the total only
	h := Hash(mustParse(t, strings.Replace(exampleFeatures(), "판매글을 올린다", "판매글을 쓴다", 1)))
	if h.Features["post"] == base.Features["post"] || h.Features["account"] != base.Features["account"] || h.Hashes[FileName] == base.Hashes[FileName] {
		t.Errorf("op change: %+v", h)
	}

	// a table post uses (its display name) changes post, not account
	h = Hash(mustParse(t, strings.Replace(exampleFeatures(), "name: 판매글 사진", "name: 사진", 1)))
	if h.Features["post"] == base.Features["post"] || h.Features["account"] != base.Features["account"] {
		t.Errorf("table change: %+v", h)
	}

	// a transition of a table post uses changes post, not account
	h = Hash(mustParse(t, strings.Replace(exampleFeatures(), "예약중: [판매중, 거래완료]", "예약중: [거래완료]", 1)))
	if h.Features["post"] == base.Features["post"] || h.Features["account"] != base.Features["account"] {
		t.Errorf("transition change: %+v", h)
	}

	// so does another initial state, with the same transitions
	h = Hash(mustParse(t, strings.Replace(exampleFeatures(), "{판매중: [예약중], 예약중: [판매중, 거래완료], 거래완료: []}", "{예약중: [판매중, 거래완료], 판매중: [예약중], 거래완료: []}", 1)))
	if h.Features["post"] == base.Features["post"] || h.Features["account"] != base.Features["account"] {
		t.Errorf("initial state change: %+v", h)
	}

	// a table no feature uses changes the total only
	extra := mustParse(t, exampleFeatures())
	extra.Tables["tags"] = Table{Name: "태그"}
	h = Hash(extra)
	if !maps.Equal(h.Features, base.Features) || h.Hashes[FileName] == base.Hashes[FileName] {
		t.Errorf("unused table: %+v", h)
	}
}
