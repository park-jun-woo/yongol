//ff:func feature=generate type=test control=sequence
//ff:what OpenAPI 시험 — PATH에 oapi-codegen이 없으면 오류, 있으면 3.1 문서(타입 배열 포함)에서 server.gen.go를 쓴다(없으면 Skip), 폴더를 못 만들면 오류
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const openAPI31 = `openapi: 3.1.0
info: {title: t, version: "1"}
paths:
  /users/{id}:
    get:
      operationId: GetUser
      parameters:
        - {name: id, in: path, required: true, schema: {type: integer, format: int64}}
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                required: [id]
                properties:
                  id: {type: integer, format: int64}
                  nick: {type: [string, "null"]}
`

func TestOpenAPI(t *testing.T) {
	dir := writeTree(t, map[string]string{"api/openapi.yaml": openAPI31, "file": "x"})
	spec := filepath.Join(dir, "api/openapi.yaml")
	if err := OpenAPI(spec, filepath.Join(dir, "file", "api"), "api"); err == nil {
		t.Fatal("outDir under a file: want an error")
	}
	if _, err := exec.LookPath("oapi-codegen"); err == nil {
		out := filepath.Join(dir, "out")
		if err := OpenAPI(spec, out, "api"); err != nil {
			t.Fatal(err)
		}
		src, _ := os.ReadFile(filepath.Join(out, "server.gen.go"))
		if !strings.Contains(string(src), "StrictServerInterface") || !strings.Contains(string(src), "Nick *string") {
			t.Fatalf("server.gen.go:\n%s", src)
		}
	} else {
		t.Log("oapi-codegen not on PATH: generation not tried")
	}
	t.Setenv("PATH", "")
	if err := OpenAPI(spec, filepath.Join(dir, "out2"), "api"); err == nil {
		t.Fatal("no oapi-codegen on PATH: want an error")
	}
}
