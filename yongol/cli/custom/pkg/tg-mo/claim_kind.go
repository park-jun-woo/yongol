//ff:func feature=tgmo type=util control=selection
//ff:what claimKind — manifest 클레임 형(int64·int32·string·uuid·bool·[]string)이 current-claim에 쓰이는 값 꼴(그 밖은 모름)
package tgmo

// claimKind returns the value kind of a current-claim field whose
// manifest claim type is typ: the generated middleware decodes the
// verified token with convert.Decode, so integers stay int64.
func claimKind(typ string) valueKind {
	switch typ {
	case "int64", "int32", "int":
		return valueInteger
	case "string", "uuid":
		return valueString
	case "bool":
		return valueBool
	case "[]string":
		return valueArray
	default:
		return valueUnknown
	}
}
