//ff:func feature=openapi type=util control=sequence
//ff:what observeValues — x-yongol-observe 항목의 값이 정해진 필드(method, kind, auth)와 그 값 목록
package openapi

// observeValues maps each field of an x-yongol-observe item whose value is
// one of a fixed list to that list. The fourth field, path, is judged by
// observePathProblem.
func observeValues() map[string][]string {
	return map[string][]string{
		"method": {"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		"kind":   {"http", "wss"},
		"auth":   {"public", "session", "bearer"},
	}
}
