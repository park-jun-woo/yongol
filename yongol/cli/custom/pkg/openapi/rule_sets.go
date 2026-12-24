//ff:func feature=openapi type=rule control=sequence
//ff:what ruleSets — 지원하는 openapi 버전과 그 버전의 단독 검사 규칙 세트(지원 목록과 세트가 함께 움직이는 한 곳)
package openapi

// ruleSets maps every `openapi:` version yongol reads to the standalone
// rules run on a file that declares it. It is the single place that says
// which versions are supported: a version that is not a key is reported
// as OAP-005 and no rule runs on that file (supportedVersions lists the
// keys). To support a new version, add its key here with its own set,
// built from an earlier set by replacing only the rules whose meaning
// changed; the existing sets are not edited. See README.md.
func ruleSets() map[string][]rule {
	return map[string][]rule{
		"3.1.0": rules310(),
	}
}
