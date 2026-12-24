//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what plain — 같은 수는 같은 글자로, 큰 정수의 자릿수는 그대로, 수가 아닌 값은 그대로
package asyncapi

import (
	"encoding/json"
	"testing"
)

func TestPlain(t *testing.T) {
	for in, want := range map[string]string{"1.0": "1", "10e-1": "1", "0.50": "0.5", "-0": "0", "9007199254740993": "9007199254740993", "1e999": "1e999"} {
		if got := plain(json.Number(in)); got != json.Number(want) {
			t.Errorf("%s: got %v, want %s", in, got, want)
		}
	}
	if plain("1.0") != "1.0" || plain(nil) != nil {
		t.Error("only numbers change")
	}
}
