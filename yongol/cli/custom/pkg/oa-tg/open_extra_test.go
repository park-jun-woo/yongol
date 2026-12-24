//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what openExtra — additionalProperties가 true거나 스키마면 참, 없거나 false면 거짓
package oatg

import "testing"

func TestOpenExtra(t *testing.T) {
	for src, want := range map[string]bool{
		`{"additionalProperties": true}`:               true,
		`{"additionalProperties": {"type": "string"}}`: true,
		`{"additionalProperties": false}`:              false,
		`{}`:                                           false,
	} {
		if got := openExtra(schemaOf(t, src)); got != want {
			t.Errorf("%s: %v", src, got)
		}
	}
}
