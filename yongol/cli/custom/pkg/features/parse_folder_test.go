//ff:func feature=features type=test control=sequence
//ff:what parseFolder — .yaml 없는 폴더 FTP-009(.md 무시, 하위 manifest.yaml FTP-011, .yml FTP-012), 원래 파일 위치 보존, 파일을 넘는 테이블 중복 FTP-005(두 위치), 빈 파일 FTL-009,문법 오류 파일은 FTL-009 없이 FTP-002, .yaml·.md 아닌 파일 FTP-012, 읽지 못하는 yaml 파일 FTP-001
package features

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFolder(t *testing.T) {
	empty := writeFiles(t, map[string]string{"README.md": "x", "sub/manifest.yaml": "features: x.yml\n", "x.yml": "tables: {}\n"})
	doc, diags := parseFolder(empty)
	expectDiags(t, diags, "FTP-009 0:0", "FTP-011 0:0", "FTP-012 0:0")
	if doc.Source.File != empty || doc.Source.At("").File != empty || len(doc.Features) != 0 {
		t.Errorf("empty: %+v", doc.Source)
	}

	dir := writeFiles(t, map[string]string{
		"a.yaml":    "tables:\n  posts: {name: 판매글}\nfeatures:\n  - {id: a, name: A, desc: d, ops: [{op: A, path: GET /a, desc: d, data: {posts: R}}]}\n",
		"b/c.yaml":  "# 한 줄\ntables:\n  posts: {name: 글}\n  users: {name: 사용자}\nfeatures:\n  - {id: b, name: B, desc: d, ops: [{op: B, path: GET /b, desc: d, data: {users: R, posts: R}}]}\n",
		"d.yaml":    "# 비었다\n",
		"e.yaml":    "x: [",
		"notes.txt": "",
	})
	doc, diags = parseFolder(dir)
	expectDiags(t, diags, "FTP-005 3:3", "FTL-009 0:0", "FTP-002 1:0", "FTP-012 0:0")
	if diags[0].File != filepath.Join(dir, "b", "c.yaml") || !strings.Contains(diags[0].Message, filepath.Join(dir, "a.yaml")+":2") {
		t.Errorf("table duplicate: %+v", diags[0])
	}
	if doc.Tables["posts"].Name != "판매글" || doc.Tables["users"].Name != "사용자" || len(doc.Features) != 2 {
		t.Errorf("merged: %+v", doc)
	}
	if pos := doc.Source.At("features[1].ops[0].op"); pos.File != filepath.Join(dir, "b", "c.yaml") || pos.Line != 6 {
		t.Errorf("position of the second file: %+v", pos)
	}
	if err := os.Symlink(filepath.Join(dir, "gone.yaml"), filepath.Join(dir, "link.yaml")); err != nil {
		t.Fatal(err)
	}
	_, diags = parseFolder(dir)
	if len(diags) != 5 || diags[3].Code != CodeRead || diags[3].File != filepath.Join(dir, "link.yaml") {
		t.Errorf("unreadable file: %v", diags)
	}
	if pos := doc.Source.At("tables.users.name"); pos.File != filepath.Join(dir, "b", "c.yaml") || pos.Line != 4 {
		t.Errorf("table position: %+v", pos)
	}
}
