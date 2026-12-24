//ff:func feature=tgmo type=util control=sequence
//ff:what fits — 값 꼴이 매개변수 꼴에 들어가는가(convert.Fit 표 조회, 표에 없으면 판정 안 함)
package tgmo

// fitTable is what convert.Fit (Plain, then json.Unmarshal into the sqlc
// type) accepts, per target kind and value kind: true fits, false fails
// at run time, missing is not judged. null fits everything (every sqlc
// type takes JSON null). A whole reserved root fits nothing (S-70: it
// would hand a request or claim map to the query whole). Not judged:
// number → integer (an integral number such as 2 becomes int64 and fits,
// 2.5 does not), string → numeric (overrides such as shopspring decimal
// take strings), string → bytea ([]byte takes only base64 text) and
// array → bytea (json takes an array of small integers),
// and anything but a root → json (pgtype or override types differ; a
// model or user code object is meant to go there) or an unknown type.
var fitTable = map[targetKind]map[valueKind]bool{
	targetInteger: {valueNull: true, valueInteger: true, valueString: false, valueBool: false, valueObject: false, valueArray: false, valueRoot: false},
	targetFloat:   {valueNull: true, valueInteger: true, valueNumber: true, valueString: false, valueBool: false, valueObject: false, valueArray: false, valueRoot: false},
	targetDecimal: {valueNull: true, valueInteger: true, valueNumber: true, valueBool: false, valueObject: false, valueArray: false, valueRoot: false},
	targetBool:    {valueNull: true, valueBool: true, valueString: false, valueInteger: false, valueNumber: false, valueObject: false, valueArray: false, valueRoot: false},
	targetString:  {valueNull: true, valueString: true, valueInteger: false, valueNumber: false, valueBool: false, valueObject: false, valueArray: false, valueRoot: false},
	targetBytes:   {valueNull: true, valueInteger: false, valueNumber: false, valueBool: false, valueObject: false, valueRoot: false},
	targetArray:   {valueNull: true, valueArray: true, valueString: false, valueInteger: false, valueNumber: false, valueBool: false, valueObject: false, valueRoot: false},
	targetJSON:    {valueNull: true, valueRoot: false},
	targetUnknown: {valueNull: true, valueRoot: false},
}

// fits reports whether a value of kind v fits a parameter of kind t
// (fitTable); judged is false when the table does not decide it.
func fits(t targetKind, v valueKind) (fit, judged bool) {
	fit, judged = fitTable[t][v]
	return fit, judged
}
