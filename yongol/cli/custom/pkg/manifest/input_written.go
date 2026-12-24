//ff:func feature=manifest type=util control=sequence
//ff:what input.written — 키 경로가 manifest에 적혀 있는지(값이 null이거나 비어 있어도)
package manifest

// written reports whether manifest.yaml has the key path, whatever its
// value: null and "" are written.
func (in *input) written(path string) bool {
	_, ok := in.keys[path]
	return ok
}
