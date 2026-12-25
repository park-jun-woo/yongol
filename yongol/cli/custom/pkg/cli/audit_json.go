//ff:func feature=cli type=util control=sequence
//ff:what auditJSON — 검사를 통과한 명세와 파일 목록을 yongol-audit/v1 JSON(끝에 줄바꿈)으로 만든다
package cli

import (
	"cmp"
	"encoding/json"
	"errors"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func auditJSON(fs *yongol.Fullstack, files []auditFile) ([]byte, error) {
	if fs.Manifest == nil || fs.Manifest.Manifest == nil {
		return nil, errors.New("manifest.yaml was not read")
	}
	md := fs.Manifest.Manifest.Metadata
	if err := cmp.Or(auditName("metadata.name", md.Name), auditName("metadata.version", md.Version)); err != nil {
		return nil, err
	}
	databases, err := auditDatabases(fs)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(auditReport{
		Format: "yongol-audit/v1", Service: md.Name, Version: md.Version,
		Files: files, Database: databases, UserInput: auditInputs(fs),
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
