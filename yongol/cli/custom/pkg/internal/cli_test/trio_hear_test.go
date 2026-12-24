//ff:func feature=cli type=test-helper control=sequence
//ff:what trioPeer.hear — 다음 메시지가 텍스트 프레임의 JSON 객체여야 하고 그것을 돌려준다
package cli_test

import (
	"encoding/json"
	"testing"
)

// hear reads the next message, which must be a JSON object in a text frame.
func (p *trioPeer) hear(t *testing.T) map[string]any {
	t.Helper()
	op, payload := p.next(t)
	var got map[string]any
	if err := json.Unmarshal(payload, &got); op != wsText || err != nil || got == nil {
		t.Fatalf("ws opcode %d with %q, want a JSON object in a text frame", op, payload)
	}
	return got
}
