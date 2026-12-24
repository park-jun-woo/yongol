//ff:func feature=manifest type=test control=sequence
//ff:what quote — 큰따옴표로 감싼다
package manifest

import "testing"

func TestQuote(t *testing.T) {
	if got := quote(`a"b`); got != `"a\"b"` {
		t.Errorf("got %s", got)
	}
}
