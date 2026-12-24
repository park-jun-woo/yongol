//ff:func feature=external type=test control=iteration dimension=1
//ff:what pascalName 시험 — operationId를 구분자에서 끊어 PascalCase로
package external

import "testing"

func TestPascalName(t *testing.T) {
	for in, want := range map[string]string{
		"getStatus": "GetStatus", "list-pets": "ListPets", "pets.find_by_id": "PetsFindById", "hold": "Hold", "2fa": "2fa", "": "",
	} {
		if got := pascalName(in); got != want {
			t.Errorf("pascalName(%q) = %q, want %q", in, got, want)
		}
	}
}
