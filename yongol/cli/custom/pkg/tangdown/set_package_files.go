//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what packageFiles — inherited and local documents share a logical package but keep their source paths
package tangdown

import "path/filepath"

func (s *Set) packageFiles() map[string][]string {
	files := map[string][]string{}
	for _, d := range s.Docs {
		if d.MountedDir == "" {
			continue
		}
		dir, _ := filepath.Abs(d.MountedDir)
		files[dir] = append(files[dir], d.Path)
	}
	return files
}
