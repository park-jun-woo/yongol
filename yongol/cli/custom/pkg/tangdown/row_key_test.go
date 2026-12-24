//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what rowKey — 테이블 키의 밑줄을 하이픈으로 바꾸고 밑줄 없는 키는 그대로 둔다
package tangdown

import "testing"

func TestRowKey(t *testing.T) {
	cases := map[string]string{"workflows": "workflows", "execution_logs": "execution-logs", "a_b_c": "a-b-c"}
	for table, want := range cases {
		if got := rowKey(table); got != want {
			t.Errorf("rowKey(%q) = %q, want %q", table, got, want)
		}
	}
}
