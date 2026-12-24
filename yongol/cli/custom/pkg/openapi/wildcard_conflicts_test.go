//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what wildcardConflicts — 같은 메서드·같은 앞부분의 다른 {이름}은 뒤 경로 키에 OAV-004, 메서드가 다르거나 고정 마디로 갈리면 없음
package openapi

import (
	"slices"
	"strings"
	"testing"
)

func TestWildcardConflicts(t *testing.T) {
	for _, c := range []struct {
		entries []string
		want    []string
	}{
		{[]string{"GET /users/{id}", "GET /users/{userId}/posts"}, []string{"11:3 OAV-004"}},
		{[]string{"GET /users/{id}", "GET /users/{ID}/posts"}, []string{"11:3 OAV-004"}},
		{[]string{"GET /users/{id}", "POST /users/{userId}/posts"}, []string{}},
		{[]string{"GET /users/{id}", "GET /users/{id}/posts"}, []string{}},
		{[]string{"GET /users/{id}", "GET /users/me"}, []string{}},
		{[]string{"GET /users/{id}", "GET /teams/{teamId}"}, []string{}},
	} {
		if got := codeLines(pathDoc(c.entries...), CodePathParamConflict); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", strings.Join(c.entries, ", "), got, c.want)
		}
	}
}
