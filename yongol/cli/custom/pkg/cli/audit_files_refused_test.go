//ff:func feature=cli type=test control=iteration dimension=1
//ff:what auditFiles — 빈 루트, 비정상 경로, 비밀 파일, 개인 홈 경로, 개인키, 조각 경계에 걸친 개인 경로를 거부
package cli

import (
	"strings"
	"testing"
)

func TestAuditFilesRefused(t *testing.T) {
	t.Setenv("HOME", "/home/audit-person")
	key := "-----BEGIN PRIVATE KEY-----"
	for name, files := range map[string]map[string]string{
		"empty":        {},
		"backslash":    {`a\b`: "x"},
		"control":      {"a\nb": "x"},
		"not utf-8":    {"a\xff": "x"},
		"bidi":         {"a\u202egpj.exe": "x"},
		"zero width":   {"a\u200bb": "x"},
		"linux home":   {"home/alice/x": "x"},
		"mac home":     {"Users/alice/x": "x"},
		"windows home": {"mnt/c/Users/alice/x": "x"},
		"root home":    {"root/x": "x"},
		"env":          {"d/.env": "x"},
		"ssh":          {".ssh/config": "x"},
		"key name":     {"server.KEY": "x"},
		"key body":     {"a.pem": key + "\nMIIEvQIBADANBgkqhkiG\n"},
		"escaped key":  {"a.json": key + `\nMIIEvQIBADANBgkqhkiG\n`},
		"home":         {"bin": "x/home/audit-person/src"},
		"home in path": {"home/audit-person/x": "x"},
		"split home":   {"bin": strings.Repeat("x", 72<<10-5) + "/home/audit-person/src"},
	} {
		if got, err := auditFiles(writeTree(t, files)); err == nil || got != nil {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
	if _, err := auditFiles(writeTree(t, map[string]string{"doc.md": key + "\n...\n"})); err != nil {
		t.Errorf("bare header: %v", err)
	}
}
