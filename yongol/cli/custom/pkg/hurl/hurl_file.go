//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what hurlFile — 파일 전체: 빈 줄·주석으로 나뉜 항목들을 글 끝까지. 항목 실패는 모두 오류
package hurl

// hurlFile reads a whole file: entries separated by blank or comment lines,
// up to the end of the text. hurl_core reads zero or more entries and then
// expects the end of the text; an entry can only fail recoverably where
// nothing but blank or comment lines is left, so stopping at the end of the
// text and reporting every entry failure is the same, and no text after the
// last entry can be skipped.
func hurlFile(r *reader) ([]Entry, *parseError) {
	var entries []Entry
	for {
		optionalLineTerminators(r)
		if r.isEOF() {
			return entries, nil
		}
		e, err := parseEntry(r)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
}
