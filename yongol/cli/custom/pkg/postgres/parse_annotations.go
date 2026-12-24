//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what parseAnnotations — 주석 본문이 @로 시작하면 @tag key=value … 를 표시 목록으로 읽는다
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// parseAnnotations reads the annotations of a comment token. A comment
// is an annotation comment when its text starts with "@"; prose comments
// return nil. Each "@tag" word starts an annotation and the "key=value"
// words after it are its arguments; any other word is reported.
func parseAnnotations(f *sourceFile, t *pg.ScanToken) []annotation {
	body, base := commentBody(f, t)
	if !strings.HasPrefix(strings.TrimSpace(body), "@") {
		return nil
	}
	var out []annotation
	for _, w := range splitWords(body, base) {
		key, value, isArg := strings.Cut(w.text, "=")
		switch {
		case strings.HasPrefix(w.text, "@"):
			out = append(out, annotation{tag: strings.ToLower(w.text[1:]), args: map[string]string{}, offset: w.offset})
		case isArg && key != "":
			addAnnotationArg(f, &out[len(out)-1], strings.ToLower(key), value, w.offset)
		default:
			f.report(w.offset, schema.CodeAnnotationArgs, "unexpected word "+w.text+" in annotation comment: arguments are key=value")
		}
	}
	return out
}
