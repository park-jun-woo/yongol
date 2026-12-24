//ff:type feature=manifest type=model
//ff:what Options — 검사 선택(프로젝트가 데이터로 주는 lint 면제, 브랜드 이미지 파일을 읽을 specs 폴더)
package manifest

// Options configure a check.
type Options struct {
	// Waive lists lint rules the project accepts deliberately, with the
	// reason (the allow-warnings of the legacy CLI). It is data, not code:
	// each entry becomes an exception that defeats the lint rebuttal in the
	// graph. Check rules cannot be waived (they have no waiver node).
	Waive map[RuleID]string
	// Dir is the specs folder (the folder of manifest.yaml) the brand
	// image rules read metadata.logo and metadata.images from
	// (MFV-062..065, MFL-015). Empty checks the manifest text alone: those
	// rules then report nothing.
	Dir string
}
