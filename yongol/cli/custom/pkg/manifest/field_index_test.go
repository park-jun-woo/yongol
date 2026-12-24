//ff:func feature=manifest type=test control=sequence
//ff:what fieldIndex — yaml 태그 이름(쉼표 뒤 옵션은 뗀다)만 필드 번호로, 태그 없음·"-"는 스키마 밖
package manifest

import (
	"reflect"
	"testing"
)

func TestFieldIndex(t *testing.T) {
	got := fieldIndex(reflect.TypeOf(struct {
		A string `yaml:"a,omitempty"`
		B string
		C string `yaml:"-"`
		D int    `yaml:"d"`
		E int    `json:"e"`
	}{}))
	if len(got) != 2 || got["a"] != 0 || got["d"] != 3 {
		t.Errorf("got %v, want map[a:0 d:3]", got)
	}
}
