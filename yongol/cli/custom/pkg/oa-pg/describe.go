//ff:func feature=oapg type=util control=sequence
//ff:what describe — type·format을 "string/date-time" 꼴로 적는다(format이 없으면 type만)
package oapg

// describe writes a type and format as "type/format", or the type alone
// without a format.
func describe(typ, format string) string {
	if format == "" {
		return typ
	}
	return typ + "/" + format
}
