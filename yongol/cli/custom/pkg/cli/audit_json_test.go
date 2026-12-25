//ff:func feature=cli type=test control=sequence
//ff:what TestAuditJSON — 고정된 항목 순서, 미확정 항목의 null, 끝 줄바꿈, 위험한 프로젝트 이름의 거부
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestAuditJSON(t *testing.T) {
	m := &manifest.Manifest{Metadata: manifest.Metadata{Name: "shop", Version: "0.1.0"}}
	fs := &yongol.Fullstack{SpecsDir: "/private/specs", Manifest: &manifest.Document{Manifest: m}}
	got, err := auditJSON(fs, []auditFile{{Path: "a.go", SHA256: "00"}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "format": "yongol-audit/v1",
  "service": "shop",
  "version": "0.1.0",
  "files": [
    {
      "path": "a.go",
      "sha256": "00"
    }
  ],
  "database": null,
  "user_input": null,
  "egress": null,
  "writable": null,
  "processes": null,
  "security": null,
  "image_digest": null,
  "admin_roles": null
}
`
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
	m.Metadata.Version = "0.1.0\n"
	if _, err := auditJSON(fs, nil); err == nil {
		t.Error("unsafe version accepted")
	}
	if _, err := auditJSON(&yongol.Fullstack{}, nil); err == nil {
		t.Error("missing manifest accepted")
	}
}
