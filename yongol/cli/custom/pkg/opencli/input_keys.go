//ff:func feature=opencli type=util control=iteration dimension=1
//ff:what inputKeys — request는 모든 입력을, query는 전역·지역 옵션만 받는다
package opencli

func (doc *Document) inputKeys(cmd Command) map[string]string {
	keys := map[string]string{}
	for _, a := range cmd.Args {
		keys[a.Name] = "argument"
	}
	for _, f := range cmd.Flags {
		keys[f.Name] = "flag"
	}
	if doc.Global != nil {
		for _, f := range doc.Global.Flags {
			keys[f.Name] = "flag"
		}
	}
	return keys
}
