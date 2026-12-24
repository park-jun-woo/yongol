//ff:func feature=features type=test control=sequence
//ff:what usedTables — 모든 op data에 나오는 테이블 키를 모으고, op가 없으면 빈 집합이다
package features

import (
	"reflect"
	"testing"
)

func TestUsedTables(t *testing.T) {
	want := map[string]bool{"posts": true, "post_images": true, "users": true}
	if got := usedTables(mustParse(t, exampleFeatures())); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := usedTables(mustParse(t, "tables:\n  logs:\n    name: 기록\n")); len(got) != 0 {
		t.Errorf("no ops: got %v", got)
	}
}
