//ff:func feature=style type=util control=selection
//ff:what nodePath — @import "tailwindcss"를 풀 node_modules(주어진 것, 아니면 CLI의 .bin 위)
package style

import "path/filepath"

// nodePath is the node_modules directory NODE_PATH points at: tw.NodePath,
// or the directory above the .bin holding the CLI. The CLI resolves
// @import "tailwindcss" from the sheet's directory, which has no
// node_modules in a specs tree.
func nodePath(tw Tailwind) string {
	switch tw.NodePath {
	case "":
		return filepath.Dir(filepath.Dir(tw.CLI))
	default:
		return tw.NodePath
	}
}
