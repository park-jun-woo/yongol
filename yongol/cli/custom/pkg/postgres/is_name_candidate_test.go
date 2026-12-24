//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what isNameCandidate — 표시 뒤가 (공백 빼고) name으로 시작하고 :가 있는 줄만 name 주석 후보로 보는지
package postgres

import "testing"

func TestIsNameCandidate(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"-- name: A :one", true},
		{"/* name: A :one */", true},
		{"--name:A", true},
		{"--   names: x", true}, // sqlc reports it rather than reading it as prose
		{"-- name A", false},
		{"-- desc: name", false},
		{"--", false},
	}
	for _, tc := range cases {
		if got := isNameCandidate(tc.line); got != tc.want {
			t.Errorf("isNameCandidate(%q) = %v, want %v", tc.line, got, tc.want)
		}
	}
}
