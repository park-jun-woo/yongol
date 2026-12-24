//ff:func feature=style type=util control=sequence
//ff:what workspace.blank — 시트 사본에서 CLI가 거부한 유틸리티를 공백으로 지우고 그 자리마다 CSV-010을 낸다
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// blank replaces every not yet blanked occurrence of utility text in the
// copy of s with spaces (positions stay as they are) and reports each
// occurrence. An empty text matches nothing.
func (w *workspace) blank(s *Sheet, text, message string) []diagnostic.Diagnostic {
	if text == "" {
		return nil
	}
	return blankSheet(w.buf[s], s, text, message)
}
