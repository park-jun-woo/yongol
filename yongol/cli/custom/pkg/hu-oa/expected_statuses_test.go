//ff:func feature=huoa type=test control=sequence
//ff:what expectedStatuses — operation마다 기대 상태 집합, HTTP *·응답 줄 없음만 있어도 빈 집합, 짝 없는 요청은 뺀다
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

func TestExpectedStatuses(t *testing.T) {
	ops := testOps(t)
	got := expectedStatuses([]call{
		{Op: &ops[0], Entry: hurl.Entry{Response: &hurl.Response{Status: 200}}},
		{Op: &ops[0], Entry: hurl.Entry{Response: &hurl.Response{Status: 404}}},
		{Op: &ops[1], Entry: hurl.Entry{Response: &hurl.Response{StatusAny: true}}},
		{Op: &ops[2]},
		{Entry: hurl.Entry{Response: &hurl.Response{Status: 200}}},
	})
	if len(got) != 3 || len(got[&ops[0]]) != 2 || !got[&ops[0]]["404"] || got[&ops[1]] == nil || len(got[&ops[1]]) != 0 || got[&ops[2]] == nil {
		t.Fatalf("%v", got)
	}
}
