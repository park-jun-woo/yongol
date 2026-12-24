//ff:type feature=generate type=model
//ff:what replaceData — go.mod replace 한 줄(모듈 경로 => 로컬 폴더)
package generate

// replaceData is one `replace Path => Dir` line of the generated go.mod.
type replaceData struct {
	Path string // module path
	Dir  string // absolute local directory holding its go.mod
}
