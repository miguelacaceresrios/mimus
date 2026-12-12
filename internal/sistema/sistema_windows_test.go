package sistema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProcesos(t *testing.T) {
	ps, err := Procesos()
	if err != nil {
		t.Fatal(err)
	}
	exe, _ := os.Executable()
	if mb, ok := ps[strings.ToLower(filepath.Base(exe))]; !ok || mb <= 0 {
		t.Fatalf("no encontré este mismo proceso (%s) con RAM > 0", filepath.Base(exe))
	}
}
