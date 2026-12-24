//ff:func feature=openapi type=test control=sequence
//ff:what Diagnostic.String — "file:line:col: CODE [level]: message"
package openapi

import "testing"

func TestDiagnosticString(t *testing.T) {
	d := Diagnostic{Pos: Pos{File: "api/openapi.yaml", Line: 3, Col: 7}, Code: CodeSpec, Level: LevelCheck, Message: "bad"}
	if got, want := d.String(), "api/openapi.yaml:3:7: OAV-001 [check]: bad"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
