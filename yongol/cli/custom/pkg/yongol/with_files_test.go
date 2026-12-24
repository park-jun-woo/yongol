//ff:func feature=orchestrator type=test-helper control=iteration dimension=1
//ff:what withFiles — accountFiles에 바꿀 파일(빈 내용이면 뺀다)을 덮은 새 맵
package yongol

// withFiles is accountFiles with over applied: a path mapped to "" is
// left out, any other replaces or adds the file.
func withFiles(over map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range accountFiles {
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
