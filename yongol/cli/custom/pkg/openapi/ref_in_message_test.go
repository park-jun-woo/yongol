//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what refInMessage — kin-openapi의 $ref 오류 문구마다 값을 꺼내고, 아니면 ""
package openapi

import "testing"

func TestRefInMessage(t *testing.T) {
	cases := map[string]string{
		`error resolving reference "./x.yaml#/A": open x.yaml: no such file`:          "./x.yaml#/A",
		`failed to resolve "components" in fragment in URI: "#/components/schemas/N"`: "#/components/schemas/N",
		`bad data in "#/components/schemas/N" (expecting ref to schema object)`:       "#/components/schemas/N",
		`cannot parse reference: "%zz": invalid URL escape`:                           "%zz",
		`unexpected ref fragment "x"`:                                                 "x",
		`the fields next to $ref "#/a" are not a schema: boom`:                        "#/a",
		`reference "http://h/x.yaml": only local files are read`:                      "http://h/x.yaml",
		`yaml: line 3: did not find expected key`:                                     "",
	}
	for msg, want := range cases {
		if got := refInMessage(msg); got != want {
			t.Errorf("%s: got %q, want %q", msg, got, want)
		}
	}
}
