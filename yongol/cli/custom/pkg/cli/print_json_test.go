//ff:func feature=cli type=test control=sequence
//ff:what printJSON — 빈 목록은 [], 진단은 소문자 키 JSON(빈 선택 키 생략), advice는 Advice 없으면 codes.yaml fix
package cli

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPrintJSON(t *testing.T) {
	var b bytes.Buffer
	printJSON(&b, nil)
	if b.String() != "[]\n" {
		t.Errorf("empty: %q", b.String())
	}
	b.Reset()
	printJSON(&b, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "a", Line: 1, Col: 2}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: "FTP-002", Message: "bad", Advice: "fix", Basis: []string{"b"}, OperationID: "Op"}})
	var got []map[string]any
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{{"file": "a", "line": 1.0, "col": 2.0, "phase": "parse", "level": "check", "code": "FTP-002", "message": "bad", "advice": "fix", "basis": []any{"b"}, "operationId": "Op"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	b.Reset()
	printJSON(&b, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "a"}, Level: diagnostic.LevelCheck, Code: "FTP-002", Message: "bad"}})
	if err := json.Unmarshal(b.Bytes(), &got); err != nil || got[0]["advice"] != codeFixes()["FTP-002"] || got[0]["advice"] == "" {
		t.Errorf("fix as advice: %v %v", got, err)
	}
}
