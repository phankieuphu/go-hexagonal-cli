package generator

import (
	"os"
	"path/filepath"
)

func GenerateProject(name string) {
	createFolders(name)
	generateFiles(name)
}

func createFolders(root string) {
	folders := []string{
		"cmd/" + root,
		"internal/domain",
		"internal/application",
		"internal/infrastructure/http",
		"internal/infrastructure/external",
		"internal/infrastructure/repository",
		"internal/infrastructure/config",
	}

	for _, f := range folders {
		os.MkdirAll(filepath.Join(root, f), 0755)
	}
}
