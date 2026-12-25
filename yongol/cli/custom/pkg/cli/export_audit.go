//ff:func feature=cli type=util control=sequence
//ff:what exportAudit — 검사한 명세와 ROOT의 파일로 감사 JSON을 만들어 요청한 파일에 쓴다
package cli

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func exportAudit(fs *yongol.Fullstack, paths []string, out string) error {
	if fs == nil || len(paths) != 2 || paths[0] != fs.SpecsDir {
		return usageErr(CodeArguments, "yongl audit: project path must match the checked source")
	}
	if out == "" {
		return usageErr(CodeArguments, "yongl audit: --out needs a file path")
	}
	if err := checkAuditTrees(paths[0], paths[1]); err != nil {
		return fmt.Errorf("yongl audit: %w", err)
	}
	files, err := auditFiles(paths[1])
	if err != nil {
		return fmt.Errorf("yongl audit: %w", err)
	}
	data, err := auditJSON(fs, files)
	if err != nil {
		return fmt.Errorf("yongl audit: %w", err)
	}
	if err := writeAudit(paths[0], paths[1], out, data); err != nil {
		return fmt.Errorf("yongl audit: %w", err)
	}
	return nil
}
