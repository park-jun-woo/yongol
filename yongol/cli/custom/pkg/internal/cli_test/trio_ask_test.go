//ff:func feature=cli type=test-helper control=sequence
//ff:what trioPeer.ask — 메시지 하나를 보내고(비면 보내지 않는다) 바로 다음 프레임이 want와 같은 JSON인지 본다
package cli_test

import (
	"encoding/json"
	"reflect"
	"testing"
)

// ask sends message, unless it is empty, and compares the very next
// message with the JSON object want.
func (p *trioPeer) ask(t *testing.T, message, want string) {
	t.Helper()
	if message != "" {
		p.send(t, wsText, message)
	}
	var expected map[string]any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if got := p.hear(t); !reflect.DeepEqual(got, expected) {
		t.Errorf("after %q: got %v, want %v", message, got, expected)
	}
}
