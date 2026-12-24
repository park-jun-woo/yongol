//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what ParseDir — 폴더 아래 .hurl 파일을 모두 이름 순으로 파싱한다(항목 없는 파일도 포함). .hurl이 하나도 없으면 HUL-001
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// ParseDir parses every .hurl file under dir (sub-directories included) in
// lexical path order. Files without entries, and files that failed, are
// kept in the result. A readable dir without any .hurl file gives
// HUL-001 (lint).
func ParseDir(dir string) ([]File, []diagnostic.Diagnostic) {
	paths, diags := collectFiles(dir)
	diags = append(diags, noTests(dir, paths, diags)...)
	files := make([]File, 0, len(paths))
	for _, p := range paths {
		f, ds := ParseFile(p)
		files = append(files, *f)
		diags = append(diags, ds...)
	}
	return files, diags
}
