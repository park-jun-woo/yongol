//ff:func feature=features type=test control=sequence
//ff:what readDocuments — 한글 뒤에 오는 둘째 문서의 FTP-006 위치는 바이트 열이다("---"는 늘 1열이라 한글이 앞서도 1, 줄은 그대로)
package features

import "testing"

func TestReadDocuments_Multibyte(t *testing.T) {
	// "---" must open its line, so the document column is 1 in bytes and in
	// characters alike; Korean before it (earlier lines, after the marker)
	// must not shift the line or the column.
	_, diags := Parse("features.yaml", []byte("tables: {글: {name: 한글}}\n--- {표: 한글}\n# 한글 주석\n---\n한글: 값\n"))
	expectDiags(t, diags, "FTP-006 2:1", "FTP-006 4:1")
}
