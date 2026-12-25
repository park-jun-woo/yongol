//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 인가 대상 생성 — 경로·접두사·작업 ID 보존, 안정된 순서, 중복·누락 및 작업 제거 확인
package generate

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateAuthz(t *testing.T) {
	root := t.TempDir()
	app := func(prefix, src string) backendApp {
		return backendApp{Eff: manifest.EffectiveApp{RoutePrefix: prefix}, App: &yongol.App{OpenAPI: &openapi.Document{T: loadOpenAPI(t, src)}}}
	}
	home := app("", `openapi: 3.1.0
info: {title: Home, version: "1"}
x-yongol-observe: [{method: GET, path: /ws, kind: wss, auth: bearer}]
paths:
  /front/: {get: {operationId: FrontSlash}}
  /front: {get: {operationId: Front}}
  /: {get: {operationId: Root, security: []}}
`)
	data := app("/api/", `openapi: 3.1.0
info: {title: Data, version: "1"}
paths:
  /items/{id}:
    put: {operationId: SaveItem}
    get: {operationId: ReadItem}
`)
	read := func(apps ...backendApp) []byte {
		t.Helper()
		if err := generateAuthz(root, "example", apps); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, "authz.json"))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	first := read(home, data)
	if !bytes.Equal(first, read(data, home)) {
		t.Fatal("input order changed output")
	}
	var got struct {
		Schema, Service string
		Operations      []authzOperation
	}
	want := []authzOperation{
		{"GET", "/", "Root"},
		{"GET", "/api/items/{id}", "ReadItem"},
		{"PUT", "/api/items/{id}", "SaveItem"},
		{"GET", "/front", "Front"},
		{"GET", "/front/", "FrontSlash"},
	}
	if err := json.Unmarshal(first, &got); err != nil || got.Schema != "yongol-authz/v1" || got.Service != "example" || !slices.Equal(got.Operations, want) {
		t.Fatalf("%v: %s", err, first)
	}
	if bytes.Contains(read(home), []byte("Item")) {
		t.Fatal("removed operations retained")
	}
	if err := generateAuthz(root, "example", []backendApp{home, home}); err == nil {
		t.Fatal("duplicate accepted")
	}
	home.App.OpenAPI.T.Paths.Value("/").Get.OperationID = ""
	if err := generateAuthz(root, "example", []backendApp{home}); err == nil {
		t.Fatal("empty operationId accepted")
	}
}
