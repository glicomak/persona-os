package store

import (
	"os"
	"path/filepath"
)

func dataDir() string {
	return GetDataPath()
}

func getPath(relative string) string {
	path := filepath.Join(dataDir(), relative)
	if err := os.MkdirAll(path, 0755); err != nil {
		panic(err)
	}
	return path
}
