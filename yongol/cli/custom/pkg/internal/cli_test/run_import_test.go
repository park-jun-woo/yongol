//ff:func feature=cli type=test control=iteration dimension=1
//ff:what runImport — PATH 수가 틀리면 YGC-002로 2, 없는 원본은 1, 바른 문서는 0(파일을 쓰고 함수를 알리며 건너뛴 operation은 경고)
package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunImport(t *testing.T) {
	doc := filepath.Join(t.TempDir(), "pay.yaml")
	if err := os.WriteFile(doc, []byte(`openapi: "3.0.3"
info: {title: Pay, version: "1"}
servers: [{url: "https://pay.example.com"}]
paths:
  /charges/{id}:
    get:
      operationId: getCharge
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {"200": {description: ok, content: {application/json: {schema: {type: object}}}}}
  /ping:
    get: {responses: {"200": {description: ok}}}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "internal", "pay")
	for _, c := range []struct {
		paths       []string
		code        int
		out, errOut string
	}{
		{nil, exitUsage, "", "got 0"},
		{[]string{doc}, exitUsage, "", "YGC-002"},
		{[]string{filepath.Join(t.TempDir(), "none.yaml"), out}, exitCheck, "", "yongl import: open"},
		{[]string{doc, out}, exitOK, "package pay, 1 functions: GetCharge", "skipped GET /ping: no operationId"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(t, append([]string{"import"}, c.paths...), &stdout, &stderr)
		if code != c.code || !strings.Contains(stdout.String(), c.out) || !strings.Contains(stderr.String(), c.errOut) {
			t.Errorf("%v: %d\nstdout %s\nstderr %s", c.paths, code, stdout.String(), stderr.String())
		}
	}
	for _, name := range []string{"funcs.go", "client.go", "get_charge.go"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Error(err)
		}
	}
}
