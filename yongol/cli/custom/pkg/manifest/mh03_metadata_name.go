//ff:func feature=manifest type=rule control=sequence
//ff:what mh03MetadataName — 프로젝트 이름과 버전의 누락 및 공백 검사
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh03MetadataName finds missing project identity fields.
func mh03MetadataName(in *input) []Finding {
	var findings []Finding
	for _, field := range []struct{ path, value string }{
		{"metadata.name", in.m.Metadata.Name},
		{"metadata.version", in.m.Metadata.Version},
	} {
		if manifestCase(policy.CheckingMFV003, map[string]any{"value": strings.TrimSpace(field.value)}) {
			findings = append(findings, Finding{Path: field.path, Message: field.path + " is required and must not be blank"})
		}
	}
	return findings
}
