package inertia

import (
	"os"
	"path/filepath"
	"sync"
)

var (
	moduleRootOnce sync.Once
	moduleRootPath string
)

// moduleRoot returns the directory that contains go.mod (repo root).
func moduleRoot() string {
	moduleRootOnce.Do(func() {
		wd, err := os.Getwd()
		if err != nil {
			moduleRootPath = "."
			return
		}
		for {
			if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
				moduleRootPath = wd
				return
			}
			parent := filepath.Dir(wd)
			if parent == wd {
				moduleRootPath = wd
				return
			}
			wd = parent
		}
	})
	return moduleRootPath
}

func repoPath(rel string) string {
	return filepath.Join(moduleRoot(), filepath.FromSlash(rel))
}

func readManifest() ([]byte, error) {
	for _, rel := range []string{
		"static/build/manifest.json",
		"static/build/.vite/manifest.json",
	} {
		data, err := os.ReadFile(repoPath(rel))
		if err == nil {
			return data, nil
		}
	}
	return nil, os.ErrNotExist
}
