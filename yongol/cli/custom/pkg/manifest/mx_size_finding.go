//ff:func feature=manifest type=helper control=sequence
//ff:what mxSizeFinding — 비지 않은 크기 문자열이 읽히지 않으면 발견 하나를 만든다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mxSizeFinding returns a finding for a non-empty size value that
// mxParseSize cannot read (the generator would silently use its default);
// the message says why.
func mxSizeFinding(path, value string) []Finding {

	_, problem := mxParseSize(value)
	if !manifestCase(policy.CheckingMFV034, map[string]any{"problem": problem, "value": value}) {
		return nil
	}
	return []Finding{{Path: path, Message: path + " " + quote(value) + " is not a size (" + problem + "); use a byte count or B/KB/MB/GB/TB/KiB/MiB/GiB/TiB such as \"10MiB\""}}
}
