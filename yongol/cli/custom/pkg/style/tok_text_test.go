//ff:func feature=style type=test control=sequence
//ff:what tokText — 공백은 한 칸, 주석은 빈 글, 그 밖은 원문
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestTokText(t *testing.T) {
	if got := tokText(tok{tt: css.WhitespaceToken, text: "\n  "}); got != " " {
		t.Errorf("whitespace = %q", got)
	}
	if got := tokText(tok{tt: css.CommentToken, text: "/* x */"}); got != "" {
		t.Errorf("comment = %q", got)
	}
	if got := tokText(tok{tt: css.StringToken, text: `"a  b"`}); got != `"a  b"` {
		t.Errorf("string = %q", got)
	}
}
