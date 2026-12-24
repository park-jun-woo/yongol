//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what specsWith — goodSpecs에 바꿀 파일(빈 내용이면 뺀다)을 덮은 새 맵
package cli_test

// specsWith is goodSpecs with over applied: a path mapped to "" is left
// out, any other replaces or adds the file.
func specsWith(over map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range goodSpecs {
		out[k] = v
	}
	for k, v := range over {
		if v == "" {
			delete(out, k)
			continue
		}
		out[k] = v
	}
	return out
}
