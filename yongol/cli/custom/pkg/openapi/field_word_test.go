//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what fieldWord — 소문자로, _·- 를 빼서
package openapi

import "testing"

func TestFieldWord(t *testing.T) {
	for in, want := range map[string]string{"newPassword": "newpassword", "new_password": "newpassword", "Contact-Email": "contactemail"} {
		if got := fieldWord(in); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}
