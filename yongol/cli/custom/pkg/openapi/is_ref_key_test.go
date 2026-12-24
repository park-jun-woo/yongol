//ff:func feature=openapi type=test control=sequence
//ff:what isRefKey — 매핑이 아니거나 값 자리·끝 자리면 false, "$ref" 키와 값이 맞을 때만 true
package openapi

import "testing"

func TestIsRefKey(t *testing.T) {
	m := yamlRoot([]byte("$ref: r\nx: r\n$ref2: r\n"))
	if !isRefKey(m, 0, "r") {
		t.Error("$ref: r must match")
	}
	if isRefKey(m, 0, "other") || isRefKey(m, 2, "r") || isRefKey(m, 1, "r") {
		t.Error("wrong value, other key, or value position must not match")
	}
	seq := yamlRoot([]byte("- $ref\n- r\n"))
	if isRefKey(seq, 0, "r") {
		t.Error("a sequence is not a mapping")
	}
	odd := yamlRoot([]byte("$ref: r\n"))
	odd.Content = odd.Content[:1]
	if isRefKey(odd, 0, "r") {
		t.Error("a key without a value must not match")
	}
	nested := yamlRoot([]byte("$ref: {a: r}\n"))
	if isRefKey(nested, 0, "r") {
		t.Error("a non-scalar value must not match")
	}
}
