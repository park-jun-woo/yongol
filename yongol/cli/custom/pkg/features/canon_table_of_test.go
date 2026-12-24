//ff:func feature=features type=test control=sequence
//ff:what canonTableOf — 키·이름·시작 상태를 담고 관계 목록과 다음 상태는 정렬 사본으로(원본 그대로), 종료 상태는 빈 목록, 빈 것은 JSON에서 빠진다
package features

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestCanonTableOf(t *testing.T) {
	in := Table{Name: "판매글", HasMany: []string{"z", "a"}, BelongsTo: []string{"users"}, States: []State{{Name: "판매중", Next: []string{"예약중"}}, {Name: "예약중", Next: []string{"판매중", "거래완료"}}, {Name: "거래완료"}}}
	got := canonTableOf("posts", in)
	if got.Key != "posts" || got.Name != "판매글" || !slices.Equal(got.HasMany, []string{"a", "z"}) || got.Initial != "판매중" || !slices.Equal(got.States["예약중"], []string{"거래완료", "판매중"}) || got.States["거래완료"] == nil {
		t.Errorf("got %+v", got)
	}
	if in.HasMany[0] != "z" || in.States[1].Next[0] != "판매중" {
		t.Error("the input must not be sorted in place")
	}
	b, _ := json.Marshal(canonTableOf("users", Table{Name: "사용자", States: []State{}}))
	if string(b) != `{"key":"users","name":"사용자"}` {
		t.Errorf("empty lists must be omitted: %s", b)
	}
}
