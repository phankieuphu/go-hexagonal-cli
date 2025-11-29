package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

func generateFiles(root string) {
	data := map[string]string{
		"Project": root,
		"Package": sanitizePackage(root),
		"Service": toPascal(sanitizePackage(root)),
	}

	templates := map[string]string{
		// CMD
		"cmd/" + root + "/main.go": "cmd/main.go.tmpl",

		// Domain
		"internal/domain/{{ .Package }}/entity.go":     "domain/entity.go.tmpl",
		"internal/domain/{{ .Package }}/repository.go": "domain/repository.go.tmpl",
		"internal/domain/{{ .Package }}/service.go":    "domain/service.go.tmpl",

		// Application
		"internal/application/{{ .Package }}/handler.go":  "application/handler.go.tmpl",
		"internal/application/{{ .Package }}/request.go":  "application/request.go.tmpl",
		"internal/application/{{ .Package }}/response.go": "application/response.go.tmpl",
		"internal/application/{{ .Package }}/command.go":  "application/command.go.tmpl",

		// Infrastructure
		"internal/infrastructure/http/controller.go": "infrastructure/http/controller.go.tmpl",
		"internal/infrastructure/http/router.go":     "infrastructure/http/router.go.tmpl",

		// External Client
		"internal/infrastructure/external/client.go": "infrastructure/external/client.go.tmpl",

		// Repository
		"internal/infrastructure/repository/dynamo.go": "infrastructure/repository/dynamo.go.tmpl",

		// Config
		"internal/infrastructure/config/config.go": "infrastructure/config/config.go.tmpl",

		// Go mod
		"go.mod": "go.mod.tmpl",
	}

	for outPath, tmplPath := range templates {
		writeFileFromTemplate(root, outPath, tmplPath, data)
	}
}

func writeFileFromTemplate(root, outPath, tmplPath string, data map[string]string) {
	resolvedPath := expandPath(outPath, data)
	fullPath := filepath.Join(root, resolvedPath)

	// Create destination folder
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		panic(fmt.Sprintf("Failed to create directory: %s", err))
	}

	tmplFullPath := filepath.Join("templates", tmplPath)

	tmpl, err := template.ParseFiles(tmplFullPath)
	if err != nil {
		panic(fmt.Sprintf("Cannot load template %s: %v", tmplPath, err))
	}

	f, err := os.Create(fullPath)
	if err != nil {
		panic(fmt.Sprintf("Cannot create file %s: %v", fullPath, err))
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		panic(fmt.Sprintf("Failed to execute template %s: %v", tmplPath, err))
	}

	fmt.Println("Generated:", resolvedPath)
}

func expandPath(path string, data map[string]string) string {
	// Support {{ .Package }} and others inside output paths
	// Example: internal/domain/{{ .Package }}/service.go
	for k, v := range data {
		placeholder := "{{ ." + k + " }}"
		path = strings.ReplaceAll(path, placeholder, v)
	}
	return path
}

func sanitizePackage(name string) string {
	// scoring-service → scoringservice
	cleaned := strings.ToLower(name)
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "_", "")
	return cleaned
}

func toPascal(s string) string {
	parts := strings.Split(s, "-")
	var out string
	for _, p := range parts {
		if p == "" {
			continue
		}
		out += strings.Title(p)
	}
	return out
}
