//ff:func feature=cli type=util control=iteration dimension=1
//ff:what onlyFile — 진단 중 한 파일의 것만 남긴다(file이 비면 모두)
package cli

import (
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// onlyFile keeps the diagnostics of file; all of them when file is "".
func onlyFile(diags []diagnostic.Diagnostic, file string) []diagnostic.Diagnostic {
	if file == "" {
		return diags
	}
	var out []diagnostic.Diagnostic
	for _, d := range diags {
		if filepath.Clean(d.File) == file {
			out = append(out, d)
		}
	}
	return out
}
