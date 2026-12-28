package unitofwork_test

import (
	"os/exec"
	"path"
	"strings"
	"testing"
)

// Examinar dependencias transitivas de producción. Las pruebas de integración
// sí pueden componer el servicio con repositorios y adaptadores concretos.
func TestCoreImports(t *testing.T) {
	const format = `{{.Module.Path}}/internal/ {{.ImportPath}} {{join .Deps " "}}`
	output, err := exec.CommandContext(t.Context(), "go", "list", "-f", format, "../...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, output)
	}
	for line := range strings.Lines(strings.TrimSpace(string(output))) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			t.Fatalf("go list: %q", line)
		}
		root, pkg := fields[0], strings.TrimPrefix(fields[1], fields[0])
		if strings.HasPrefix(pkg, "robots/") {
			continue
		}
		layer := path.Base(pkg)
		for _, dep := range fields[2:] {
			local := strings.TrimPrefix(dep, root)
			if strings.HasPrefix(local, "robots/") || strings.HasPrefix(local, "robotics/salus/") || local == "robotics/salus" {
				t.Errorf("%s depende de un modelo concreto: %s", pkg, dep)
			}
			if layer != "domain" && layer != "service" && layer != "unitofwork" {
				continue
			}
			if dep == "database/sql" || strings.HasPrefix(dep, "modernc.org/") {
				t.Errorf("%s depende de persistencia: %s", pkg, dep)
			}
			if local != dep {
				switch path.Base(local) {
				case "sqlite", "controller", "adapter", "repository":
					t.Errorf("%s depende de infraestructura: %s", pkg, dep)
				}
			}
		}
	}
}
