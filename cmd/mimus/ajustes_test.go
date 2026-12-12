package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEscribirConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MIMUS_DIR", filepath.Join(dir, "mods"))
	ruta := filepath.Join(dir, "mimus.toml")
	orig := "# mis ajustes\nmod = \"yuno\"\ncharla = true    # comentario\n\n[[vigilar]]\nproceso = \"obs64.exe\"\nmod = \"no-tocar\"\n"
	if err := os.WriteFile(ruta, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	err := escribirConfig(map[string]string{"mod": "michi", "tamano": "novela", "posicion": "", "charla": "false", "charla_cada": ""})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(ruta)
	s := string(b)
	for _, debe := range []string{"# mis ajustes", "mod = \"michi\"", "charla = false", "tamano = \"novela\"", "[[vigilar]]", "proceso = \"obs64.exe\"", "mod = \"no-tocar\""} {
		if !strings.Contains(s, debe) {
			t.Errorf("falta %q en:\n%s", debe, s)
		}
	}
	if strings.Contains(s, "posicion") || strings.Contains(s, "yuno") {
		t.Errorf("no debió quedar posicion ni yuno:\n%s", s)
	}
	if strings.Index(s, "tamano") > strings.Index(s, "[[vigilar]]") {
		t.Errorf("tamano quedó dentro de [[vigilar]]:\n%s", s)
	}
	cfg, err := leerConfig()
	if err != nil || cfg.Mod != "michi" || cfg.Tamano != "novela" || cfg.Charla == nil || *cfg.Charla || len(cfg.Vigilar) != 1 {
		t.Errorf("leerConfig = %+v, %v", cfg, err)
	}
}
