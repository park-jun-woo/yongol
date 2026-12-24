//ff:func feature=manifest type=test control=sequence
//ff:what mh06MetadataTitle — 없거나 한 줄 제목은 통과, 공백뿐·줄바꿈·제어 문자는 metadata.title에서 걸린다
package manifest

import "testing"

func TestMh06MetadataTitle(t *testing.T) {
	expectFindings(t, mh06MetadataTitle(testInput(t, "metadata:\n  name: shop\n")))
	expectFindings(t, mh06MetadataTitle(testInput(t, "metadata:\n  title: Acme Shop — 한글 상점\n")))
	expectFindings(t, mh06MetadataTitle(testInput(t, "metadata:\n  title: \"  \"\n")), "metadata.title")
	expectFindings(t, mh06MetadataTitle(testInput(t, "metadata:\n  title: \"Acme\\nShop\"\n")), "metadata.title")
	expectFindings(t, mh06MetadataTitle(testInput(t, "metadata:\n  title: \"Acme\\tShop\"\n")), "metadata.title")
}
