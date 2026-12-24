//ff:func feature=external type=util control=sequence
//ff:what reservedFile — 공용 생성 파일 이름(funcs.go, client.go)
package external

// reservedFile is the file name of a shared generated file (funcs,
// client), which no operation file may take.
func reservedFile(name string) string { return name + ".go" }
