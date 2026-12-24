//ff:func feature=huoa type=test control=sequence
//ff:what requiredNames — 스키마와 allOf 부분의 required를 정렬해 한 번씩, nil 스키마는 없음
package huoa

import "testing"

func TestRequiredNames(t *testing.T) {
	got := requiredNames(schemaOf(t, `{"required": ["b", "a"], "allOf": [{"required": ["c", "a"]}]}`))
	if sprint(got) != "[a b c]" {
		t.Fatalf("%v", got)
	}
	if requiredNames(nil) != nil {
		t.Fatal("nil")
	}
}
