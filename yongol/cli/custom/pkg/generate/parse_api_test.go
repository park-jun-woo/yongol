//ff:func feature=generate type=test control=sequence
//ff:what parseAPI 시험 — StrictServerInterface와 응답 타입, 인터페이스 없음·읽기 실패는 오류
package generate

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseAPI(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"ok.go":   "package api\nimport \"context\"\nconst x = 1\nfunc f() {}\ntype (\n\tGetMe200JSONResponse struct{}\n\tStrictServerInterface interface {\n\t\tGetMe(ctx context.Context) error\n\t}\n)\ntype Other interface{ M() }\n",
		"none.go": "package api\ntype A struct{}\n",
		"bad.go":  "package",
	})
	got, err := parseAPI(filepath.Join(dir, "ok.go"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []apiOp{{Name: "GetMe", Responses: []apiResponse{{200, "GetMe200JSONResponse", true}}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if _, err := parseAPI(filepath.Join(dir, "none.go")); err == nil {
		t.Error("no StrictServerInterface: want an error")
	}
	if _, err := parseAPI(filepath.Join(dir, "bad.go")); err == nil {
		t.Error("bad source: want an error")
	}
}
