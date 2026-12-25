//ff:func feature=generate type=test-helper control=sequence
//ff:what asyncModule — generateAsync의 출력과 internal/convert, 실행 시험(testdata/async)을 담은 임시 모듈 m
package generate

import (
	"os"
	"path/filepath"
	"testing"
)

const asyncGoMod = `module m

go 1.27.5

require (
	github.com/coder/websocket v1.8.17
	github.com/gin-gonic/gin v1.12.0
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/tangine/tangine/go v1.0.2
	golang.org/x/text v0.44.0
)
`

func asyncModule(t *testing.T) string {
	t.Helper()
	test, err := os.ReadFile(filepath.Join("testdata", "async", "runtime_test.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	limits, err := os.ReadFile(filepath.Join("testdata", "async", "limits_test.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	relay, err := os.ReadFile(filepath.Join("testdata", "async", "relay_test.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	own, err := os.ReadFile(filepath.Join("..", "..", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join("testdata", "async", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeTree(t, map[string]string{"go.mod": asyncGoMod, "go.sum": string(own) + string(sums), "internal/async/chat/runtime_test.go": string(test), "internal/async/chat/relay_test.go": string(relay), "internal/async/limits_test.go": string(limits)})
	if err := renderTemplate("convert.go.tmpl", filepath.Join(dir, "internal", "convert", "convert.go"), nil); err != nil {
		t.Fatal(err)
	}
	if err := generateAsync(dir, "m", []backendApp{asyncApp(t)}); err != nil {
		t.Fatal(err)
	}
	return dir
}
