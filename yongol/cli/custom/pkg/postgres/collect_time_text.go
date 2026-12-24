//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what collectTimeText — 식 트리에서 시각 값을 글자 타입으로 바꾸는 캐스트를 모두 모은다(MOV-005)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	pg "github.com/pganalyze/pg_query_go/v6"
	"github.com/tangine/tangine/go/pkg/tangine"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// collectTimeText appends every cast in the message tree m that turns a
// time value into a character type (NOW()::TEXT, CAST(CURRENT_DATE AS
// VARCHAR), ...). A matching cast is not searched further.
func collectTimeText(m protoreflect.Message, out *[]*pg.TypeCast) {
	if tc, ok := m.Interface().(*pg.TypeCast); ok {
		ctx := tangine.NewContext()
		ctx.Set("textTarget", textCastTypes[lastName(tc.GetTypeName().GetNames())])
		ctx.Set("timeValue", isTimeValue(tc.GetArg()))
		if score, _ := policy.CheckingMOV005(ctx, nil); score > 0 {
			*out = append(*out, tc)
			return
		}
	}
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case fd.Message() == nil || fd.IsMap():
		case fd.IsList():
			for i := 0; i < v.List().Len(); i++ {
				collectTimeText(v.List().Get(i).Message(), out)
			}
		default:
			collectTimeText(v.Message(), out)
		}
		return true
	})
}
