//ff:func feature=external type=generator control=iteration dimension=1
//ff:what renderFiles — 생성 패키지의 파일 전부를 메모리에: funcs.go, client.go, do마다 파일
package external

// renderFiles renders every file of the generated package, by file name:
// funcs.go (package doc naming title and source, and Funcs), client.go
// (with base as the default base address) and one file per do.
func renderFiles(pkg, title, source, base string, ops []operation) (map[string][]byte, error) {
	files := map[string][]byte{}
	var err error
	files[reservedFile("funcs")], err = render("funcs.go.tmpl", map[string]any{
		"Package": pkg, "Title": title, "Source": source, "Ops": ops,
	})
	if err != nil {
		return nil, err
	}
	files[reservedFile("client")], err = render("client.go.tmpl", map[string]any{"Package": pkg, "BaseURL": base})
	if err != nil {
		return nil, err
	}
	for _, o := range ops {
		files[o.File], err = render("op.go.tmpl", map[string]any{"Package": pkg, "Op": o})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}
