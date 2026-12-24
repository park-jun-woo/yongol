//ff:func feature=orchestrator type=util control=sequence
//ff:what bindBinary — 상속한 명령과 기능 경로의 실행 파일 이름을 맞춘다
package yongol

import "strings"

func (a *App) bindBinary(name string) {
	doc := a.OpenCLI
	old := doc.Info.Binary
	rename := func(line string) string {
		if line == old {
			return name
		}
		if strings.HasPrefix(line, old+" ") {
			return name + line[len(old):]
		}
		return line
	}
	doc.Info.Binary = name
	doc.Info.Title = name
	for i := range doc.Commands {
		c := &doc.Commands[i]
		if c.CommandLine == old {
			c.Segment = name
		}
		c.CommandLine = rename(c.CommandLine)
		c.CommandLineRaw = rename(c.CommandLineRaw)
	}
	if doc.Global != nil {
		for i, f := range doc.Global.Flags {
			if s, ok := f.Default.(string); ok {
				doc.Global.Flags[i].Default = strings.ReplaceAll(s, "${binary}", name)
			}
		}
	}
	if a.Features == nil {
		return
	}
	for _, f := range a.Features.Features {
		for i, o := range f.Ops {
			f.Ops[i].Path = rename(o.Path)
		}
	}
}
