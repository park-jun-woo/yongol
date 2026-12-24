//ff:func feature=postgres type=util control=sequence
//ff:what sourceFile.report — 오프셋 위치에 진단 하나를 쌓는다
package postgres

// report records a diagnostic at the given byte offset.
func (f *sourceFile) report(offset int, code, message string) {
	f.diags = append(f.diags, newDiagnostic(f.pos(offset), code, message))
}
