//ff:func feature=oatg type=rule control=iteration dimension=1
//ff:what fits — 값 꼴이 응답 스키마 형에 맞는지(convert.Fit 기준: 모름·null은 맞음, 정수는 number에도, 문자열은 date-time·date·uuid format까지)
package oatg

import (
	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/oa-tg/internal/oatg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// fits reports whether a value of shape src fills the response property
// of schema dst the way convert.Fit decodes it into the oapi-codegen
// response type: an untraced value or schema type, and null, always fit;
// a number property takes integers too; otherwise the types must be
// equal, and a string property of a typed format takes a
// literal that parses in it (literalFormat) or an input of the same
// format.
func fits(src shape, dst *openapi3.Schema) bool {
	format := ""
	if dst != nil {
		format = dst.Format
	}
	formats := []string{src.Format}
	if src.Literal {
		formats = nil
		for _, f := range []string{"date-time", "date", "uuid"} {
			if literalFormat(src.Value, f) {
				formats = append(formats, f)
			}
		}
	}
	ctx := tangine.NewContext()
	ctx.Set("target", schemaType(dst))
	ctx.Set("source", src.Type)
	ctx.Set("format", format)
	ctx.Set("sourceFormats", formats)
	score, _ := policy.CheckingOATGV006(ctx, nil)
	return score <= 0
}
