//ff:func feature=features type=parser control=iteration dimension=1
//ff:what parseFolder — features 폴더의 .yaml 파일을 경로 순으로 읽어 Document 하나로 합친다. 파일이 없으면 FTP-009, 빈 파일(tables·features 키가 없음)은 FTL-009
package features

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// parseFolder reads every catalog file of dir (folderFiles) and merges
// them, in path order, into one Document: the tables of all files, and the
// features one file after another. Every position keeps its own file. A
// table defined in two files is FTP-005 at the later one (the first is
// read); duplicate feature ids and ops across files are left to Check,
// which reports both places. The Document's own source is dir.
// Diagnostics are sorted.
func parseFolder(dir string) (*Document, []diagnostic.Diagnostic) {
	doc := &Document{Source: &Source{File: dir, Positions: map[string]diagnostic.Pos{"": {File: dir}}}}
	files, diags := folderFiles(dir)
	if len(files) == 0 {
		diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: dir}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeFolderEmpty, Message: "features folder has no .yaml file", Advice: "put the catalog files (.yaml) in the folder, or point manifest.yaml features at the catalog file"})
	}
	for _, f := range files {
		part, d := ParseFile(f)
		diags = append(diags, d...)
		if part == nil {
			continue
		}
		if featureVerdict(policy.CheckingFTL009, map[string]any{
			"tables":    part.Tables,
			"features":  part.Features,
			"generable": diagnostic.Generable(d),
		}) {
			diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: f}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelLint, Code: CodeFileEmpty, Message: "file declares no table and no feature", Advice: "move tables or features into it, or remove it"})
		}
		diags = append(diags, mergeDocument(doc, part)...)
	}
	diagnostic.Sort(diags)
	return doc, diags
}
