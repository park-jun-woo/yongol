//ff:func feature=manifest type=parser control=sequence
//ff:what join — 키 경로에 마디 하나를 붙인다
package manifest

// join appends key to the dotted path.
func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}
