package unitofwork_test

import (
	"os/exec"
	"strings"
	"testing"
)

// go list también detecta ciclos y dependencias transitivas del núcleo.
func TestCoreImports(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", ".", "../identity/service", "../identity/domain").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, output)
	}
	for _, path := range strings.Fields(string(output)) {
		if path == "database/sql" || strings.Contains(path, "/internal/sqlite") || strings.Contains(path, "/internal/robotics/salus") || strings.HasPrefix(path, "modernc.org/") {
			t.Errorf("dependencia de infraestructura en núcleo: %s", path)
		}
	}
}
