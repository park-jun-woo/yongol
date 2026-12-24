//ff:type feature=style type=model
//ff:what workspace — Tailwind CLI를 돌릴 임시 사본(시트별 경로·작업 바이트, 앱 폴더 기준 상대 배치 유지)
package style

// workspace holds working copies of the sheets of a set under a temporary
// directory, at their paths relative to the app folder. Build blanks the
// utilities the CLI rejected in these copies, never in the originals.
type workspace struct {
	dir    string
	sheets []*Sheet
	path   map[*Sheet]string
	buf    map[*Sheet][]byte
}
