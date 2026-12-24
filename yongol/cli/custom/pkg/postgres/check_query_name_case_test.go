//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkQueryNameCase — A-Z로 시작하지 않거나 "_"가 든 이름만 MOV-003으로 진단하는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCheckQueryNameCase(t *testing.T) {
	cases := map[string]int{
		"UserFindByID": 0, "U": 0, "": 0,
		"userGet": 1, "user_get": 1, "User_Get": 1, "_User": 1,
	}
	for name, want := range cases {
		got := checkQueryNameCase(schema.Query{Name: name})
		if len(got) != want || want == 1 && got[0].Code != schema.CodeQueryNameCase {
			t.Errorf("%q: %v", name, got)
		}
	}
}
