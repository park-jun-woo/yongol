//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.reportFailures — 공식 스키마 위반을 원문 위치의 AAV-001로 옮긴다(같은 것은 한 번)
package asyncapi

import (
	"fmt"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var english = message.NewPrinter(language.English)

func (r *reader) reportFailures(ls []*jsonschema.ValidationError) {
	seen := map[string]bool{}
	for _, l := range ls {
		at := strings.Join(l.InstanceLocation, ".")
		msg := at + ": " + l.ErrorKind.LocalizedString(english)
		if at == "" {
			msg = l.ErrorKind.LocalizedString(english)
		}
		if seen[msg] {
			continue
		}
		seen[msg] = true
		if k, ok := l.ErrorKind.(*kind.AdditionalProperties); ok {
			r.reportUnknownKeys(l.InstanceLocation, k.Properties)
			continue
		}
		if _, ok := l.ErrorKind.(*kind.OneOf); ok {
			msg = fmt.Sprintf("%s: matches none of the objects AsyncAPI allows here", at)
		}
		r.report(CodeSpec, r.locate(l.InstanceLocation), msg, "")
	}
}
