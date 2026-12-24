//ff:func feature=manifest type=test control=sequence
//ff:what mh03MetadataName — 이름과 버전이 있으면 통과, 비었거나 공백뿐이면 걸린다
package manifest

import "testing"

func TestMh03MetadataName(t *testing.T) {
	expectFindings(t, mh03MetadataName(testInput(t, "metadata: {name: shop, version: '0.1.0'}")))
	expectFindings(t, mh03MetadataName(testInput(t, "metadata: {name: ' ', version: '0.1.0'}")), "metadata.name")
	expectFindings(t, mh03MetadataName(testInput(t, "metadata: {name: shop}")), "metadata.version")
	expectFindings(t, mh03MetadataName(testInput(t, "metadata: {name: shop, version: '  '}")), "metadata.version")
	expectFindings(t, mh03MetadataName(testInput(t, "kind: Project\n")), "metadata.name", "metadata.version")
}
