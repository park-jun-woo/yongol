//ff:func feature=cli type=command control=sequence
//ff:what checkHurl — 폴더면 하위까지 .hurl 전부, 파일이면 그 하나를 파싱한다(Hurl은 파싱 진단뿐)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkHurl parses every .hurl file under a directory, or one file.
func checkHurl(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	if isDir {
		_, diags := hurl.ParseDir(path)
		return diags
	}
	_, diags := hurl.ParseFile(path)
	return diags
}
